#!/bin/bash

BINARIES_URL="https://github.com/mazezen/command-fanyi/releases/download/v1.0.4/command-fanyi-darwin-arm64"

INSTALL_DIR="$HOME/command-fanyi"
TARGET_DIR="/usr/local/bin"
BIN_NAME="fanyi"

# 删除旧程序（如果存在）
if [ -e "$INSTALL_DIR/$BIN_NAME" ] || [ -L "$INSTALL_DIR/$BIN_NAME" ]; then
    echo "发现旧程序，正在删除 $INSTALL_DIR/$BIN_NAME ..."
    rm -f "$INSTALL_DIR/$BIN_NAME"
fi

if [ -e "$TARGET_DIR/$BIN_NAME" ] || [ -L "$TARGET_DIR/$BIN_NAME" ]; then
    echo "发现旧程序链接，正在删除 $TARGET_DIR/$BIN_NAME ..."
    sudo rm -f "$TARGET_DIR/$BIN_NAME"
fi

# 创建安装目录
if [ ! -d "$INSTALL_DIR" ]; then
    echo "创建目录 $INSTALL_DIR ..."
    mkdir -p "$INSTALL_DIR"
fi

echo "正在从 GitHub 下载二进制文件..."
curl -L -o "$INSTALL_DIR/$BIN_NAME" "$BINARIES_URL"

if [ $? -eq 0 ]; then
    chmod +x "$INSTALL_DIR/$BIN_NAME"
    echo "二进制文件下载完成并已设置可执行权限。"
else
    echo "下载失败。"
    exit 1
fi

echo "正在创建符号链接到 /usr/local/bin ..."
sudo ln -sf "$INSTALL_DIR/$BIN_NAME" "$TARGET_DIR/$BIN_NAME"

echo "安装完成！"
