package main

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// 演示 Go 语言的 JSON 处理

// 结构体标签控制 JSON 序列化
type Person struct {
	Name string `json:"name"`         // 序列化时使用 "name"
	Age  int    `json:"age,omitempty"` // 为空时省略
	Email string `json:"-"`            // 忽略此字段
}

// 嵌套结构体
type Address struct {
	City    string `json:"city"`
	Country string `json:"country"`
}

type Employee struct {
	Person
	Address
	Company string `json:"company"`
}

// 驼峰命名转换
type Config struct {
	MaxConnections int    `json:"maxConnections"`
	TimeoutSeconds int    `json:"timeoutSeconds"`
	DebugMode      bool   `json:"debugMode"`
}

// 自定义序列化
type CustomTime struct {
	Year  int
	Month int
	Day   int
}

// 实现 MarshalJSON 方法
func (ct CustomTime) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%d-%02d-%02d"`, ct.Year, ct.Month, ct.Day)), nil
}

// 实现 UnmarshalJSON 方法
func (ct *CustomTime) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	// 简单解析 "2024-01-15" 格式
	fmt.Sscanf(s, "%d-%d-%d", &ct.Year, &ct.Month, &ct.Day)
	return nil
}

func main() {
	// ========== 结构体转 JSON ==========
	fmt.Println("=== 结构体转 JSON ===")

	p := Person{
		Name:  "张三",
		Age:   25,
		Email: "zhangsan@example.com",
	}

	// 序列化
	jsonData, err := json.Marshal(p)
	if err != nil {
		fmt.Printf("序列化失败: %v\n", err)
		return
	}
	fmt.Printf("JSON: %s\n", jsonData)

	// 格式化输出
	prettyData, _ := json.MarshalIndent(p, "", "  ")
	fmt.Printf("格式化 JSON:\n%s\n", string(prettyData))

	// ========== JSON 转结构体 ==========
	fmt.Println("\n=== JSON 转结构体 ===")

	jsonStr := `{"name":"李四","age":30,"email":"lisi@example.com"}`
	var p2 Person
	err = json.Unmarshal([]byte(jsonStr), &p2)
	if err != nil {
		fmt.Printf("反序列化失败: %v\n", err)
		return
	}
	fmt.Printf("反序列化结果: %+v\n", p2)

	// ========== 嵌套结构体 ==========
	fmt.Println("\n=== 嵌套结构体 ===")

	emp := Employee{
		Person:  Person{Name: "王五", Age: 35},
		Address: Address{City: "北京", Country: "中国"},
		Company: "Google",
	}

	empJSON, _ := json.MarshalIndent(emp, "", "  ")
	fmt.Printf("员工 JSON:\n%s\n", string(empJSON))

	// ========== 使用 map ==========
	fmt.Println("\n=== 使用 Map ===")

	// JSON 转 map
	jsonMap := `{"name":"赵六","skills":["Go","Python","Java"]}`
	var m map[string]interface{}
	json.Unmarshal([]byte(jsonMap), &m)
	fmt.Printf("Map: %+v\n", m)

	// Map 转 JSON
	m2 := map[string]interface{}{
		"title": "测试",
		"count": 42,
		"active": true,
	}
	mapJSON, _ := json.Marshal(m2)
	fmt.Printf("Map JSON: %s\n", mapJSON)

	// ========== 自定义时间格式 ==========
	fmt.Println("\n=== 自定义序列化 ===")

	ct := CustomTime{Year: 2024, Month: 1, Day: 15}
	ctJSON, _ := json.Marshal(ct)
	fmt.Printf("自定义时间 JSON: %s\n", ctJSON)

	var ct2 CustomTime
	json.Unmarshal([]byte(`"2024-03-14"`), &ct2)
	fmt.Printf("解析结果: %d-%02d-%02d\n", ct2.Year, ct2.Month, ct2.Day)

	// ========== 流式解码 ==========
	fmt.Println("\n=== 流式解码 ===")

	reader := bytes.NewReader([]byte(`{"name":"test","age":20}`))
	decoder := json.NewDecoder(reader)
	var p3 Person
	decoder.Decode(&p3)
	fmt.Printf("流式解码: %+v\n", p3)
}
