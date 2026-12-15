#!/bin/bash
set -e
cd /root/pod2/dst/
exeFile=$(find release[0-9]*.[0-9]*.[0-9]* | sort -V | tail -n 1)
echo "执行文件为：$exeFile"
chmod +x /root/pod2/dst/$exeFile
/root/pod2/dst/$exeFile