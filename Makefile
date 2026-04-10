# [Input] 本地 Go 工具链、项目源码目录与可选安装目标目录变量。
# [Output] 提供测试、构建、安装与清理的统一命令入口。
# [Pos] 根目录构建编排文件，服务于本地重建、安装与升级流程。

BINARY := vibe-switch
CMD_PATH := ./cmd/vibe-switch
BUILD_DIR ?= bin
BIN_PATH := $(BUILD_DIR)/$(BINARY)
INSTALL_DIR ?= $(HOME)/.local/bin

.PHONY: test build install reinstall uninstall clean

test:
	go test ./...

build:
	mkdir -p $(BUILD_DIR)
	go build -o $(BIN_PATH) $(CMD_PATH)

install:
	BUILD_DIR="$(BUILD_DIR)" INSTALL_DIR="$(INSTALL_DIR)" BINARY_NAME="$(BINARY)" CMD_PATH="$(CMD_PATH)" ./scripts/install.sh

reinstall: install

uninstall:
	rm -f $(INSTALL_DIR)/$(BINARY)

clean:
	rm -f $(BIN_PATH)
