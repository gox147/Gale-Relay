// sunshine-ctl 是 Sunshine 4K60 竞技串流的「Gox 控制面」启动器。
//
// 它把 gx/sunshine 能力以外挂模块的方式注册到 Gox 运行时, 用于运行控制面脚本
// (配对 / 游戏库 / 竞技配置下发 / 启动串流命令生成)。
//
// 架构分工:
//   - Gale-Relay (本仓库 cmd/sunshine + gx/sunshine) = 控制面: 配对 / 游戏库 / 配置 / 会话
//   - Sunshine 服务 = 数据面: GPU 零拷贝抓帧 + NVENC/AMF/QSV 硬编 + UDP/FEC
//   - Moonlight 客户端 = 呈现面: 硬解 + GPU 上屏 + 原生输入
//
// 用法:
//
//	sunshine-ctl <脚本.js>   执行控制面脚本 (内含 import "gx/sunshine")
//	sunshine-ctl             启动 REPL
package main

import (
	"fmt"
	"os"

	"github.com/14752222/Gox/object"
	"github.com/14752222/Gox/stdlib"
	"github.com/14752222/Gox/vm"
	_ "github.com/gox147/Gale-Relay/sunshine" // 注册 gx/sunshine 控制面模块
)

const version = "1.0.0"

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		repl()
		return
	}
	switch args[0] {
	case "version", "--version":
		fmt.Println("sunshine-ctl " + version + " (gx/sunshine on Gox runtime)")
		return
	case "help", "--help", "-h":
		fmt.Println("sunshine-ctl — Sunshine 4K60 竞技串流控制面")
		fmt.Println()
		fmt.Println("用法:")
		fmt.Println("  sunshine-ctl <脚本.js>   执行控制面脚本")
		fmt.Println("  sunshine-ctl             启动 REPL")
		return
	}
	runFile(args[0])
}

func runFile(path string) {
	engine, err := vm.EvalFileVM(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	result := engine.LastPopped()
	if result != nil {
		if _, isUndef := result.(*object.Undefined); !isUndef {
			fmt.Println(result.Inspect())
		}
	}
	if err := engine.RunTimers(); err != nil {
		fmt.Fprintf(os.Stderr, "timer error: %v\n", err)
		os.Exit(1)
	}
}

func repl() {
	globals := stdlib.SetupGlobals()
	fmt.Println("sunshine-ctl REPL (gx/sunshine 已注册)")
	fmt.Println("Type :exit to quit")
	for {
		fmt.Print("> ")
		var line string
		if _, err := fmt.Scanln(&line); err != nil {
			return
		}
		if line == ":exit" || line == ":quit" {
			return
		}
		result, err := vm.EvalWithGlobals(line, globals)
		if err != nil {
			fmt.Println("  " + err.Error())
			continue
		}
		if result != nil {
			if _, isUndef := result.(*object.Undefined); !isUndef {
				fmt.Println(result.Inspect())
			}
		}
	}
}
