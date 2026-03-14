# Go JSON Demo

## 简介

演示 Go 语言中的 JSON 序列化和反序列化。

## 基本原理

encoding/json 提供 Marshal/Unmarshal 功能。结构体标签控制序列化行为。

## 启动和使用

### 环境要求
- Go 1.21+

### 安装和运行

```bash
cd go-json-demo
go run main.go
```

## 教程

### 结构体标签

```go
type Person struct {
    Name  string `json:"name"`
    Age   int    `json:"age,omitempty"`
    Email string `json:"-"`
}
```

### 序列化

```go
p := Person{Name: "张三", Age: 25}
data, _ := json.Marshal(p)
fmt.Println(string(data))
```

### 反序列化

```go
jsonStr := `{"name":"李四","age":30}`
var p Person
json.Unmarshal([]byte(jsonStr), &p)
```

### 自定义序列化

```go
func (t CustomTime) MarshalJSON() ([]byte, error) {
    return []byte(fmt.Sprintf(`"%d-%02d-%02d"`, t.Year, t.Month, t.Day)), nil
}
```

### 要点

1. 标签控制字段名和行为
2. omitempty 忽略空值
3. - 完全忽略字段
4. 可以实现 Marshaler 接口自定义
