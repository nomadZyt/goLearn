# Go 语言学习笔记 - 2026-12-01

> 对应练习目录：[demo-1](../demo-1)（[dataTypeChange.go](../demo-1/dataTypeChange.go)、[index.go](../demo-1/index.go)）

## 一、今日学习概览

今日重点学习了 Go 语言的**数据类型转换**与**多包导入 / 同包多文件调用**：

| 转换方向 | 常用方式 | 返回值 | 说明 |
| --- | --- | --- | --- |
| 数值 ↔ 数值 | `T(x)`（如 `float64(age)`、`int(age2)`） | 目标类型值 | 必须显式转换；浮点转整型会直接截断小数部分 |
| `int` → `string` | `strconv.Itoa(i)` / `fmt.Sprintf("%d", i)` | `string` | 不会失败，无 `error` 返回值 |
| `string` → `int` | `strconv.Atoi(s)` | `(int, error)` | 字符串非法时会返回错误 |
| `float64` → `string` | `strconv.FormatFloat(f, fmt, prec, bitSize)` | `string` | 可控制格式与精度，无 `error` 返回值 |
| `string` → `float64` | `strconv.ParseFloat(s, bitSize)` | `(float64, error)` | 字符串非法时会返回错误 |
| `bool` → `string` | `strconv.FormatBool(b)` / `fmt.Sprintf("%t", b)` | `string` | 不会失败，无 `error` 返回值 |
| `string` → `bool` | `strconv.ParseBool(s)` | `(bool, error)` | 仅接受规定的真/假字符串字面值 |

---

## 二、多包导入与同包多文件调用

### 1. 导入多个包

导入多个标准库或外部包时，推荐使用括号分组写法，每个包占一行：

```go
import (
	"fmt"
	"strconv"
)
```

### 2. 同包多文件调用

`demo-1/index.go` 与 `demo-1/dataTypeChange.go` 同属于 `package main`，因此在 `index.go` 的 `main()` 中可以直接调用 `dataTypeChange()`：

```go
// demo-1/index.go
func main() {
	// ...
	// 同包里的函数可以直接调用。dataTypeChange 定义在 dataTypeChange.go
	dataTypeChange()
}
```

> 运行时需在 `demo-1` 目录下执行 `go run .`（编译运行当前整个 `main` 包）；若仅执行 `go run index.go` 会因找不到 `dataTypeChange` 定义而报错。

---

## 三、数值类型之间的显式转换

Go 不支持不同数值类型之间的隐式转换，需使用 `目标类型(变量)` 进行显式转换：

```go
// 整型 -> 浮点型
var age int = 18
var age1 float64 = 18.5
var result = age1 + float64(age) // 36.5

// 浮点型 -> 整型（向零截断，直接丢弃小数部分）
var age2 float64 = 18.5
var age3 int = int(age2)         // 18
```

---

## 四、`strconv` 包：字符串与基本类型互转

`strconv` 是 Go 标准库中专门用于基本数据类型与字符串相互转换的包。

### 1. 整型与字符串互转（`Itoa` / `Atoi`）

- **`strconv.Itoa(i int) string`**（Integer to ASCII）：将 `int` 转为十进制字符串。
- **`strconv.Atoi(s string) (int, error)`**（ASCII to Integer）：将十进制字符串解析为 `int`，返回转换结果和可能的错误；若明确不需要错误值，可用空白标识符 `_` 忽略。

```go
// int -> string
var age4 int = 18
var age5 string = strconv.Itoa(age4) // "18"

// string -> int（检查错误）
var age6 string = "18"
age7, err := strconv.Atoi(age6)
if err != nil {
	fmt.Println("转换失败", err)
}

// string -> int（使用 _ 忽略错误）
age8, _ := strconv.Atoi(age6)
```

### 2. 浮点型与字符串互转（`ParseFloat` / `FormatFloat`）

- **`strconv.ParseFloat(s string, bitSize int) (float64, error)`**：将字符串解析为浮点数，`bitSize` 通常传 `32` 或 `64`（决定精度与范围校验，但函数返回类型固定为 `float64`）。
- **`strconv.FormatFloat(f float64, fmt byte, prec, bitSize int) string`**：将浮点数格式化为字符串。
  - `fmt`：格式字符，如 `'f'`（普通小数形式，不含指数）、`'e'`（科学计数法）、`'g'`（自动选择更简洁格式）。
  - `prec`：小数精度；`-1` 表示使用能精确还原该值的最少小数位数。
  - `bitSize`：源浮点位宽（`32` 或 `64`）。

```go
// string -> float64
age10, err := strconv.ParseFloat("18.5", 64)
if err != nil {
	fmt.Println("转换失败", err)
}

// float64 -> string
age12 := strconv.FormatFloat(18.5, 'f', -1, 64) // "18.5"
```

### 3. 布尔型与字符串互转（`FormatBool` / `ParseBool`）

- **`strconv.FormatBool(b bool) string`**：`true` → `"true"`，`false` → `"false"`。
- **`strconv.ParseBool(str string) (bool, error)`**：将特定字符串解析为布尔值。
  - 解析为 `true`：`"1"`, `"t"`, `"T"`, `"TRUE"`, `"true"`, `"True"`
  - 解析为 `false`：`"0"`, `"f"`, `"F"`, `"FALSE"`, `"false"`, `"False"`
  - 其他任何值均返回错误。

```go
// bool -> string
age14 := strconv.FormatBool(true) // "true"

// string -> bool
age16, err := strconv.ParseBool("true")
if err != nil {
	fmt.Println("转换失败", err)
}
```

---

## 五、`fmt.Sprintf` 格式化转换与常见动词

除了 `strconv`，还可以使用 `fmt.Sprintf` 按格式模板将任意值转为字符串（适合同时拼接多个值或自定义格式）：

```go
age20 := fmt.Sprintf("%d", 18)   // "18"
age24 := fmt.Sprintf("%t", true) // "true"（布尔值用 %t，不能用 %b）
```

常用格式化动词速查：

| 动词 | 用途 | 示例输出 |
| --- | --- | --- |
| `%T` | 输出变量的类型 | `string`、`int` |
| `%v` | 按默认格式输出变量的值 | `18`、`true` |
| `%#v` | 按 Go 语法格式输出值 | `"18"` |
| `%d` | 十进制整数 | `18` |
| `%b` | 二进制整数 | `10010` |
| `%f` | 浮点数 | `18.500000` |
| `%s` | 字符串 | `18` |
| `%t` | 布尔值 | `true` / `false` |

---

## 六、字符串拼接

Go 不允许字符串与数字直接用 `+` 拼接，必须先把数字显式转换为字符串，再进行拼接：

```go
// 字符串 + 数字
age27 := "18" + strconv.Itoa(18) // "1818"

// 数字 + 字符串
age30 := strconv.Itoa(18) + "18" // "1818"

// 字符串 + 字符串
age33 := "18" + "18"             // "1818"
```

---

## 七、今日代码实测输出

在 `demo-1` 目录执行 `go run .`，实际输出如下：

```text
hello go !!
张三 18 李四 20
王五 30
 0
 0
赵六 40
孙七 50
Hello, World! *******************************
36.5
18
类型：#string 值：18
类型：#string 值：18
18
18
18
18
18.5
18.5
true
true
true
1818
1818
1818
```

---

## 八、学习小贴士与勘误

整理今日代码和注释时顺便梳理了几处容易混淆的细节：

1. **只有“字符串 → 其他类型”才会返回 `error`**：`dataTypeChange.go` 第 47 行（`Itoa`）、第 64 行（`FormatFloat`）、第 69 行（`FormatBool`）的注释中写到“返回两个参数，第二个参数是错误信息”，属于复制自 `Atoi`/`Parse*` 的残留。实际上 `Itoa`、`FormatFloat`、`FormatBool` 这类“基本类型 → 字符串”的函数不会失败，**只返回 1 个 `string`**；只有 `Atoi`、`ParseFloat`、`ParseBool` 这类解析函数返回 `(值, error)`。
2. **`strconv.ParseBool` 的合法输入范围**：第 76 行注释列出的 `"yes"` / `"no"` / `"y"` / `"n"` / `"on"` / `"off"` 并不被 Go 标准库的 `strconv.ParseBool` 支持，传入这些字符串会报 `invalid syntax` 错误。合法取值仅限 `"1"`, `"t"`, `"T"`, `"TRUE"`, `"true"`, `"True"` 和 `"0"`, `"f"`, `"F"`, `"FALSE"`, `"false"`, `"False"`。
3. **浮点转整型是截断而非四舍五入**：`int(18.5)` 得到 `18`，`int(18.9)` 同样得到 `18`（向零截断）；如需四舍五入应使用标准库 `math.Round`。
4. **`fmt.Printf` 中 `#` 的位置**：第 30~31 行的 `"类型：#%T 值：%v\n"` 中，`#` 位于 `%T` 之外，会被原样当作字符 `#` 打印（因此输出 `#string`），且这两行重复输出了一次。若希望以 Go 语法形式打印值（例如给字符串加上引号），应把 `#` 放在 `%` 后写作 `%#v`。
5. **`FormatFloat` 的 `prec = -1` 含义**：第 66 行中 `-1` 表示输出能够精确表示该浮点数的最短小数位数（而非固定默认小数位）；如果需要固定小数位数（如保留两位小数 `"18.50"`），可传入 `2`。
6. **错误处理后的流程控制**：在 `if err != nil` 分支中，演示代码仅打印了错误但未 `return`，实际开发中通常需要在出错时 `return` 或做降级处理，避免继续使用解析失败后返回的零值。
