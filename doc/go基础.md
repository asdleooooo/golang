## 安装

添加环境变量，项目创建的地址
GOPATH:地址自定义就可以了

**go相关指令**
- go version，查看go的版本
- go env，查看go的环境
    - 后期安装的go的环境，放在GOROOT对应的目录下面

## 第一个go文件

- 必须要有main包
- func表示后面是一个函数
- 每行代码结尾没有分号
- 必须要main函数
- 运行：go run 文件名
- 编译成二进制：go build 文件名

```
{
    "go.toolsManagement.autoUpdate": true,

    "[go]": {
        "editor.defaultFormatter": "golang.go",
        "editor.formatOnSave": true,
        "editor.codeActionsOnSave": {
            "source.organizeImports": "explicit"
        }
    },

    "gopls": {
        "ui.semanticTokens": true,
        "staticcheck": true,
        "gofumpt": true,
        "analyses": {
            "unusedparams": true,
            "shadow": true,
            "nilness": true,
            "unusedwrite": true
        }
    }
}

VS Code
│
├── Go 插件
│   ├── 自动更新工具
│   ├── 保存时格式化
│   ├── 保存时整理 import
│   │
│   └── gopls
│       ├── 语义高亮
│       ├── staticcheck
│       ├── gofumpt
│       └── 各种代码分析

```

## go代码注释

不参与程序运行，仅作说明性作用
注释的格式

## go基础

### 变量

**变量的定义**

- 变量是程序中用于存储数据的具名位置。变量的类型规定了它可以保存的数据的种类，以及可以对数据进行的操作
- 变量在语言语义上是一个有名字、能保存值的对象；它实际上占不占一块独立内存、合适分配，由编译器和运行时决定

**变量的声明**
- 先声明，后赋值
    - var age int
    - age = 10
- 声明时指定类型并赋值
    - var age int = 10
- 用var声明并让go推断类型
    - var age = 10
- 短变量声明(会自动推断类型)
    - age := 10
- 一次声明多个变量
    - var width, height int = 10, 20

包级变量一定要用var，希望变量从默认值开始需要使用var

**不同类型变量的默认值**

| 类型 | 零值 | 示例 |
| --- | --- | --- |
| 整数类型（`int`、`int32` 等） | `0` | `var age int` |
| 浮点类型（`float32`、`float64`） | `0` | `var price float64` |
| 复数类型 | `0` | `var c complex128` |
| 布尔类型（`bool`） | `false` | `var ok bool` |
| 字符串（`string`） | `""`（空字符串） | `var name string` |
| 指针 | `nil` | `var p *int` |
| 切片 | `nil` | `var nums []int` |
| 映射（`map`） | `nil` | `var scores map[string]int` |
| 通道（`chan`） | `nil` | `var ch chan int` |
| 函数类型 | `nil` | `var fn func()` |
| 接口类型 | `nil` | `var v any` |

`nil` 表示这些类型当前没有指向或包含一个可用的值，可以理解为“空”。它是指针、切片、映射、通道、函数和接口类型的零值；数值、布尔值和字符串不能用 `nil` 表示。

```go
var p *int
fmt.Println(p == nil) // true

var nums []int
nums = append(nums, 1) // nil 切片可以 append

var scores map[string]int
scores = make(map[string]int) // nil 映射需要先初始化才能写入
scores["小明"] = 90
```

