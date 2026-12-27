' 后台静默启动 mise 安装的 MySQL（无控制台窗口）
Dim q, shell, cmd
q = Chr(34)
Set shell = CreateObject("WScript.Shell")
cmd = q & "C:\Users\57809\AppData\Local\mise\installs\conda-mysql-server\9.7.4\Library\bin\mysqld.exe" & q & _
      " --defaults-file=" & q & "D:\Codes\deepal-log-api\my.ini" & q
shell.Run cmd, 0, False
