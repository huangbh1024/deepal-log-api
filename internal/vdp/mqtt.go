package vdp

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"strconv"
	"time"
)

// 最小 MQTT 3.1.1 客户端（TLS）：只实现 VDP 流程用得到的 CONNECT/SUBSCRIBE/PUBLISH/PUBACK。
// 参考 work 里已验证过的 Python 实现（mqtt_live2.py / mqtt_probe.py），报文逐字节一致。

type packet struct {
	typ   byte // 固定头高 4 位：3=PUBLISH、9=SUBACK、13=PINGRESP …
	flags byte // 固定头低 4 位（PUBLISH 的 dup/qos/retain 在这里）
	body  []byte
}

type mqttClient struct {
	conn    net.Conn
	br      *bufio.Reader
	pending []packet // 读 SUBACK 时顺手读到、还没消费的包
}

func dialMQTT(ctx context.Context, host string, port int) (*mqttClient, error) {
	dialer := &tls.Dialer{
		NetDialer: &net.Dialer{Timeout: 15 * time.Second},
		Config:    &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12},
	}
	raw, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		return nil, fmt.Errorf("TLS 连接 %s:%d 失败: %w", host, port, err)
	}
	return &mqttClient{conn: raw, br: bufio.NewReaderSize(raw, 64*1024)}, nil
}

func (c *mqttClient) Close() error { return c.conn.Close() }

func (c *mqttClient) setDeadline(t time.Time) { _ = c.conn.SetDeadline(t) }

func (c *mqttClient) writePacket(typ, flags byte, body []byte) error {
	out := make([]byte, 0, len(body)+5)
	out = append(out, typ<<4|flags)
	out = appendVarint(out, len(body))
	out = append(out, body...)
	_ = c.conn.SetWriteDeadline(time.Now().Add(15 * time.Second))
	_, err := c.conn.Write(out)
	return err
}

func (c *mqttClient) readPacket() (packet, error) {
	first, err := c.br.ReadByte()
	if err != nil {
		return packet{}, err
	}
	length, mult := 0, 1
	for i := 0; ; i++ {
		b, err := c.br.ReadByte()
		if err != nil {
			return packet{}, err
		}
		length += int(b&0x7F) * mult
		if b&0x80 == 0 {
			break
		}
		mult *= 128
		if i > 3 {
			return packet{}, fmt.Errorf("MQTT 剩余长度不合法")
		}
	}
	body := make([]byte, length)
	if _, err := io.ReadFull(c.br, body); err != nil {
		return packet{}, err
	}
	return packet{typ: first >> 4, flags: first & 0x0F, body: body}, nil
}

func (c *mqttClient) connect(clientID, username, password string, keepAlive uint16) error {
	var body []byte
	body = appendString(body, "MQTT")
	body = append(body, 4)    // 协议级别 4 = MQTT 3.1.1（实测 broker 也接 3.1.1）
	body = append(body, 0xC2) // username + password + clean session
	body = append(body, byte(keepAlive>>8), byte(keepAlive))
	body = appendString(body, clientID)
	body = appendString(body, username)
	body = appendString(body, password)
	if err := c.writePacket(1, 0, body); err != nil {
		return fmt.Errorf("发送 CONNECT: %w", err)
	}
	p, err := c.readPacket()
	if err != nil {
		return fmt.Errorf("等待 CONNACK: %w", err)
	}
	if p.typ != 2 || len(p.body) < 2 {
		return fmt.Errorf("期待 CONNACK，收到 type=%d", p.typ)
	}
	if p.body[1] != 0 {
		return fmt.Errorf("broker 拒绝连接，CONNACK return code=%d", p.body[1])
	}
	return nil
}

func (c *mqttClient) subscribe(packetID uint16, topics []string) error {
	body := []byte{byte(packetID >> 8), byte(packetID)}
	for _, topic := range topics {
		body = appendString(body, topic)
		body = append(body, 1) // 请求 QoS 1（App 也是 1）
	}
	if err := c.writePacket(8, 2, body); err != nil { // SUBSCRIBE 固定头低 4 位必须是 2
		return fmt.Errorf("发送 SUBSCRIBE: %w", err)
	}
	for {
		p, err := c.readPacket()
		if err != nil {
			return fmt.Errorf("等待 SUBACK: %w", err)
		}
		if p.typ == 9 {
			for _, code := range p.body[2:] {
				if code == 0x80 {
					return fmt.Errorf("broker 拒绝订阅（SUBACK 0x80）")
				}
			}
			return nil
		}
		c.pending = append(c.pending, p)
	}
}

func (c *mqttClient) publish(topic string, payload []byte) error {
	body := appendString(nil, topic)
	body = append(body, payload...)
	if err := c.writePacket(3, 0, body); err != nil { // QoS 0
		return fmt.Errorf("发送 PUBLISH %s: %w", topic, err)
	}
	return nil
}

func (c *mqttClient) publishJSON(topic string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("序列化 %s 的报文: %w", topic, err)
	}
	return c.publish(topic, body)
}

// nextPublish 读下一条 PUBLISH（QoS 1 的自动回 PUBACK），其它类型（PINGRESP/SUBACK）跳过。
func (c *mqttClient) nextPublish(deadline time.Time) (topic string, payload []byte, err error) {
	for {
		var p packet
		if len(c.pending) > 0 {
			p, c.pending = c.pending[0], c.pending[1:]
		} else {
			c.setDeadline(deadline)
			p, err = c.readPacket()
			if err != nil {
				return "", nil, err
			}
		}
		if p.typ != 3 {
			continue
		}
		topic, payload, packetID, err := parsePublish(p.flags, p.body)
		if err != nil {
			return "", nil, err
		}
		if packetID != 0 {
			_ = c.writePacket(4, 0, []byte{byte(packetID >> 8), byte(packetID)}) // PUBACK
		}
		return topic, payload, nil
	}
}

func parsePublish(flags byte, body []byte) (topic string, payload []byte, packetID uint16, err error) {
	if len(body) < 2 {
		return "", nil, 0, fmt.Errorf("PUBLISH 报文太短")
	}
	topicLen := int(binary.BigEndian.Uint16(body[:2]))
	if len(body) < 2+topicLen {
		return "", nil, 0, fmt.Errorf("PUBLISH topic 长度超出报文")
	}
	topic = string(body[2 : 2+topicLen])
	rest := body[2+topicLen:]
	if qos := (flags >> 1) & 3; qos > 0 {
		if len(rest) < 2 {
			return "", nil, 0, fmt.Errorf("PUBLISH 缺 packet id")
		}
		packetID = binary.BigEndian.Uint16(rest[:2])
		rest = rest[2:]
	}
	return topic, rest, packetID, nil
}

func appendString(dst []byte, s string) []byte {
	dst = append(dst, byte(len(s)>>8), byte(len(s)))
	return append(dst, s...)
}

func appendVarint(dst []byte, n int) []byte {
	for {
		encoded := byte(n % 128)
		n /= 128
		if n > 0 {
			encoded |= 0x80
		}
		dst = append(dst, encoded)
		if n == 0 {
			return dst
		}
	}
}
