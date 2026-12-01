/**
* 数据类型转换
 */

package main

// 导入包 ,导入多个包时使用括号括起来，换行符
import (
	"fmt"
	"strconv"
)

func dataTypeChange() {
	fmt.Println("Hello, World! *******************************")
	// 整数类型转换为浮点数类型
	var age int = 18
	var age1 float64 = 18.5
	var result = age1 + float64(age)
	fmt.Println(result)
	// 浮点数类型转换为整数类型
	var age2 float64 = 18.5
	var age3 int = int(age2)
	fmt.Println(age3)

	// 整数类型转换为字符串类型
	var age4 int = 18
	// strconv 是 Go 语言中的一个包，用于将字符串转换为其他数据类型，或者将其他数据类型转换为字符串
	// Itoa 是 "Integer to String (ASCII)" 的缩写，表示将整数转换为字符串
	var age5 string = strconv.Itoa(age4)
	fmt.Printf("类型：#%T 值：%v\n", age5, age5)
	fmt.Printf("类型：#%T 值：%v\n", age5, age5)

	// 字符串类型转换为整数类型
	var age6 string = "18"
	// Atoi 是 "ASCII to Integer" 的缩写，表示将字符串转换为整数，返回两个参数，第一个参数是转换后的整数，第二个参数是错误信息，如果不需要错误信息，可以使用 _ 忽略
	age7, err := strconv.Atoi(age6)
	if err != nil {
		fmt.Println("转换失败", err)
	}
	fmt.Println(age7)

	age8, _ := strconv.Atoi(age6)
	fmt.Println(age8)

	// 整数类型转换成 字符串
	var age17 int = 18
	// Itoa 是 "Integer to String (ASCII)" 的缩写，表示将整数转换为字符串，返回两个参数，第一个参数是转换后的整数，第二个参数是错误信息，如果不需要错误信息，可以使用 _ 忽略
	age18 := strconv.Itoa(age17)
	fmt.Println(age18)

	// 整数转换成字符串，使用 fmt.Sprintf 函数
	var age19 int = 18
	age20 := fmt.Sprintf("%d", age19) // %d 表示整数，%f 表示浮点数，%s 表示字符串，%t 表示布尔，%b 表示整数的二进制
	fmt.Println(age20)

	// 字符串类型转换为浮点数类型
	var age9 string = "18.5"
	age10, err := strconv.ParseFloat(age9, 64)
	if err != nil {
		fmt.Println("转换失败", err)
	}
	fmt.Println(age10)

	// 浮点数类型转换为字符串类型, FormatFloat 是 "Format Float" 的缩写，表示将浮点数转换为字符串，返回两个参数，第一个参数是转换后的字符串，第二个参数是错误信息，如果不需要错误信息，可以使用 _ 忽略
	var age11 float64 = 18.5
	age12 := strconv.FormatFloat(age11, 'f', -1, 64) // -1 表示使用默认精度，64 表示使用64位精度, 'f' 表示使用浮点数格式
	fmt.Println(age12)

	// 布尔类型转换为字符串类型, FormatBool 是 "Format Boolean" 的缩写，表示将布尔类型转换为字符串，返回两个参数，第一个参数是转换后的字符串，第二个参数是错误信息，如果不需要错误信息，可以使用 _ 忽略
	var age13 bool = true
	age14 := strconv.FormatBool(age13)
	fmt.Println(age14)

	// 字符串类型转换为布尔类型, ParseBool 是 "Parse Boolean" 的缩写，表示将字符串转换为布尔类型，返回两个参数，第一个参数是转换后的布尔类型，第二个参数是错误信息，如果不需要错误信息，可以使用 _ 忽略
	var age15 string = "true"
	age16, err := strconv.ParseBool(age15) // 返回true，原始值必须是， "true", "1", "t", "T", "TRUE", "True", "yes", "Yes", "YES", "y", "Y", "on", "On", "ON", 返回false，原始值必须是， "false", "0", "f", "F", "FALSE", "False", "no", "No", "NO", "n", "N", "off", "Off", "OFF"
	if err != nil {
		fmt.Println("转换失败", err)
	}
	fmt.Println(age16)

	// 布尔类型转换为字符串，使用 fmt.Sprintf。布尔值要用 %t，不能用 %b
	var age23 bool = true
	age24 := fmt.Sprintf("%t", age23) // %t 表示布尔类型，%d 表示整数，%f 表示浮点数，%s 表示字符串，%b 表示整数的二进制
	fmt.Println(age24)

	// 字符串+数字
	var age25 string = "18"
	var age26 int = 18
	age27 := age25 + strconv.Itoa(age26)
	fmt.Println(age27)

	// 数字+字符串
	var age28 int = 18
	var age29 string = "18"
	age30 := strconv.Itoa(age28) + age29
	fmt.Println(age30)

	// 字符串+字符串
	var age31 string = "18"
	var age32 string = "18"
	age33 := age31 + age32
	fmt.Println(age33)
}
