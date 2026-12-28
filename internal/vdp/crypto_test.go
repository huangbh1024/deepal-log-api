package vdp

import (
	"bytes"
	"testing"
)

// 这组密文是 Python 版（work/mqtt_probe.py 同款 aes_encrypt）算出来的，用来保证 Go 的实现跟 App 一致。
const (
	testSecretKey = "S3cr3tKeyForTest12345678"
	testReqID     = "40003001260512340000016822071141_1798473392341715"
	testCipher    = "lKfT+uBE2P0wUzoej+SH8Wnxe8cFlF/Vhs070O3nl6gev72gwyli+vwP5UECT4A45jhON6wtqiPgXwhYyXkGCCcKsnao38Ee5I6OqrxWXwortU8e3bQjWyCnIqcLgknD"
	testPlain     = `[{"order":1,"service_code":"car_condition"}]`
)

func TestDecryptPayloadMatchesPythonVector(t *testing.T) {
	plain, err := decryptPayload(testCipher, testSecretKey, testReqID)
	if err != nil {
		t.Fatalf("decryptPayload: %v", err)
	}
	if string(plain) != testPlain {
		t.Fatalf("明文 = %q, want %q", plain, testPlain)
	}
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	sealed, err := encryptPayload([]byte(testPlain), testSecretKey, testReqID)
	if err != nil {
		t.Fatalf("encryptPayload: %v", err)
	}
	plain, err := decryptPayload(sealed, testSecretKey, testReqID)
	if err != nil {
		t.Fatalf("decryptPayload: %v", err)
	}
	if !bytes.Equal(plain, []byte(testPlain)) {
		t.Fatalf("roundtrip = %q, want %q", plain, testPlain)
	}
}

func TestDecryptPayloadRejectsWrongKey(t *testing.T) {
	if _, err := decryptPayload(testCipher, "wrong-key-wrong-key-wrong-key", testReqID); err == nil {
		t.Fatal("用错密钥应该报错")
	}
}
