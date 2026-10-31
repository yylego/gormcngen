package models

// StudentScore is a result row of a join, not a table, its columns get generated into result.gen.go
// StudentScore 是连表查询的结果行，不是数据表，它的列定义生成到 result.gen.go
type StudentScore struct {
	StudentName string
	Subject     string
	Points      int
}
