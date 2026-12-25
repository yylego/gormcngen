<!-- TEMPLATE (ZH) BEGIN: BADGES -->

[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/gormcngen/release.yml?branch=main&label=BUILD)](https://github.com/yylego/gormcngen/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/gormcngen)](https://pkg.go.dev/github.com/yylego/gormcngen)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/gormcngen/main.svg)](https://coveralls.io/github/yylego/gormcngen?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.27%2B-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/gormcngen.svg)](https://github.com/yylego/gormcngen/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/gormcngen)](https://goreportcard.com/report/github.com/yylego/gormcngen)

<!-- TEMPLATE (ZH) CLOSE: BADGES -->

# gormcngen

`gormcngen`: 赋予 GORM 模型使用 Columns() 获取列名的函数

就像 Java 生态系统中的 `MyBatis Plus`，它允许开发人员使用像 `Example::getName` 这样的表达式获取列名。

就像 Python 生态系统中的 `SQLAlchemy`，它通过 `Example.name` 这样的类属性提供映射的列。

`gormcngen` 也为 Go 模型赋予 **类型安全** 的列引用功能。

---

## 生态系统

![GORM Type-Safe Ecosystem](https://github.com/yylego/gormcnm/raw/main/assets/gormcnm-ecosystem.svg)

---

<!-- TEMPLATE (ZH) BEGIN: LANGUAGE NAVIGATION -->

## 英文文档

[ENGLISH README](README.md)

<!-- TEMPLATE (ZH) CLOSE: LANGUAGE NAVIGATION -->

---

## 语言生态对比

| 语言       | ORM           | 类型安全列名       | 示例                                    |
| ---------- | ------------- | ------------------ | --------------------------------------- |
| **Java**   | MyBatis Plus  | `Example::getName` | `wrapper.eq(Example::getName, "alice")` |
| **Python** | SQLAlchemy    | `Example.name`     | `query.filter(Example.name == "alice")` |
| **Go**     | **GORMCNGEN** | `cls.Name.Eq()`    | `db.Where(cls.Name.Eq("alice"))`        |

---

## 安装

```bash
go get github.com/yylego/gormcngen
```

## 重要说明

从 Go 代码调用 gormcngen。示例把生成入口放在测试文件中，再通过 `go generate` 调用。

## 快速开始

### 1. 创建项目结构

设置基本的项目结构，为模型和生成的代码创建专门的 DIR：

```bash
# 创建 models DIR
mkdir -p internal/models
```

### 2. 定义 GORM 模型

定义您的数据模型，gormcngen 将为这些模型生成列访问方法：

创建 `internal/models/models.go`：

```go
package models

type Account struct {
    ID       uint   `gorm:"primaryKey"`
    Username string `gorm:"uniqueIndex;size:100"`
    Mailbox  string `gorm:"index;size:255"`
    Age      int    `gorm:"column:age"`
    IsActive bool   `gorm:"default:true"`
}
```

### 3. 编写生成逻辑

在测试文件中编写代码生成逻辑，配置生成选项并设置要处理的模型。

**注意**: 在 Go 中，使用测试文件生成源代码是一种常见的做法。

创建 `internal/models/models.gen_test.go`：

```go
//go:build gormcngen_generate || generate

package models

import (
    "testing"

    "github.com/yylego/gormcngen"
    "github.com/yylego/runpath/runtestpath"
)

//go:generate go test -run ^TestGenerateModels$ -tags=gormcngen_generate
func TestGenerateModels(t *testing.T) {
    // 同目录下 models.gen.go 的路径，文件不存在时自动创建
    absPath := runtestpath.SrcPath(t)
    t.Log(absPath)

    // 默认选项适配 gormrepo：导出的 AccountColumns、接收者 "c"、类型检查和 TableColumns()
    options := gormcngen.NewOptions()

    // 定义要处理的模型
    models := []any{
        &Account{},
    }

    // 创建配置并执行生成
    cfg := gormcngen.NewConfigs(models, options, absPath)
    cfg.WithGoBuildDirective(gormcngen.DirectiveSkipGenerate)  // 这是默认值，写出来是为了让人看见
    cfg.Gen()
}
```

`Gen()` 不会改动手写的文件：文件不存在时新建，只有一行 `package` 时写进去，第一行是 `// Code generated using gormcngen. DO NOT EDIT.` 时更新。路径指到其他文件时，例如把 `models.gen.go` 写成 `models.go`，会直接 panic，文件保持原样。模型改名或从包里删除后，下一次 `Gen()` 会把它原来的列代码从生成文件里移除。

文件生成以后，也可以要求它必须存在，目的是防止生成到错误的位置，测试文件改名时能马上发现：`absPath := osmustexist.FILE(runtestpath.SrcPath(t))`，`osmustexist` 来自 `github.com/yylego/osexistpath`。

### 4. 执行生成

运行测试来触发代码生成，生成的代码将自动写入到目标文件中：

```bash
# 整理依赖
go mod tidy

# 在项目根目录生成，再验证产物
go generate ./internal/models
go test ./internal/models
```

🎉 **生成完成！** 您的 `models.gen.go` 文件现在包含了生成的列访问方法。

生成的 `models.gen.go` 将包含：

```go
// Code generated using gormcngen. DO NOT EDIT.
// This file was auto generated via github.com/yylego/gormcngen

//go:build !gormcngen_generate

// Generated from: models.gen_test.go:27 -> models.TestGenerateModels
// ========== GORMCNGEN:DO-NOT-EDIT-MARKER:END ==========

package models

import "github.com/yylego/gormcnm"

func (c *Account) Columns() *AccountColumns {
    return c.TableColumns(gormcnm.NewPlainDecoration())
}

func (c *Account) TableColumns(decoration gormcnm.ColumnNameDecoration) *AccountColumns {
    return &AccountColumns{
        // Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
        ID:       gormcnm.Cmn(c.ID, "id", decoration),
        Username: gormcnm.Cmn(c.Username, "username", decoration),
        Mailbox:  gormcnm.Cmn(c.Mailbox, "mailbox", decoration),
        Age:      gormcnm.Cmn(c.Age, "age", decoration),
        IsActive: gormcnm.Cmn(c.IsActive, "is_active", decoration),
    }
}

type AccountColumns struct {
    // Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
    gormcnm.ColumnOperationClass
    // Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
    ID       gormcnm.ColumnName[uint]
    Username gormcnm.ColumnName[string]
    Mailbox  gormcnm.ColumnName[string]
    Age      gormcnm.ColumnName[int]
    IsActive gormcnm.ColumnName[bool]
}
```

🚀 **设置完成！** 您现在拥有了模型的类型安全列访问方法。

### 5. 在业务逻辑中使用

现在在编写业务代码时，您可以使用生成的类型安全列方法进行数据库查询：

```go
var account Account
cls := account.Columns()

// 列名来自模型，值有类型检查
err := db.Where(cls.Username.Eq("alice")).
         Where(cls.Age.Gte(18)).
         Where(cls.IsActive.Eq(true)).
         First(&account).Error
```

### 生成选项

默认值适配 gormrepo，大多数项目直接用 `NewOptions()`，只设置跟默认不一样的选项：

| 选项                              | 默认值  | 作用                                                                        |
| --------------------------------- | ------- | --------------------------------------------------------------------------- |
| `WithExportedColumns(bool)`       | `true`  | 导出的 `AccountColumns`，或不导出的 `accountColumns`                        |
| `WithRecvName(string)`            | `"c"`   | `Columns()` 和 `TableColumns()` 的接收者名称                                |
| `WithTypeCheck(bool)`             | `true`  | 对能从模型零值读取的字段，在编译时核对列类型                                |
| `WithTableColumns(bool)`          | `true`  | 生成 `TableColumns(decoration)`，关闭时移除同一输出文件中带生成标记的旧方法 |
| `WithUseTagName(bool)`            | `false` | 用 `cnm` 标签给字段命名，如中文字段名                                       |
| `WithTagKeyName(string)`          | `"cnm"` | 存放字段名的标签键，需要 `WithUseTagName(true)`                             |
| `WithExcludeUntaggedFields(bool)` | `false` | 跳过没有标签的字段，需要 `WithUseTagName(true)`                             |
| `WithEmbedColumnOperations(bool)` | `true`  | 内嵌 `gormcnm.ColumnOperationClass`，以便使用 `cls.Kw(...)` 等方法          |
| `WithMatchIgnoreExportable(bool)` | `true`  | 查找已有的列结构体时忽略首字母大小写                                        |
| `WithColumnsMethod(bool)`         | `true`  | 文件里还没有 `Columns()` 时新增                                             |
| `WithNestedColumns(bool)`         | `false` | 内嵌结构体的列按字段名分组，如 `cols.Model.ID`                              |

要让嵌套分组共用一个具名类型（如 `ModelColumns`），在配置上设置 `WithNestedTypeNames`，见[嵌套列组的具名类型](#嵌套列组的具名类型)。

构建约束与生成文件头一同添加。已有手写构建约束的文件应使用 `WithNoBuildDirective()`，以保留原约束。

```go
// 用 cnm 标签起中文字段名，并自定义接收者名称
options := gormcngen.NewOptions().
    WithUseTagName(true).
    WithRecvName("one")

// 批量处理多个模型
models := []any{&Account{}, &Product{}, &Item{}, &Client{}}
configs := gormcngen.NewConfigs(models, options, absPath)
configs.WithGoBuildDirective(gormcngen.DirectiveSkipGenerate)
configs.Gen()
```

## 构建指令（解决重新生成问题）

当你修改 GORM 模型（如删除或重命名字段）时，`models.gen.go` 中的生成代码仍然引用旧字段，导致编译错误。这会造成"先有鸡还是先有蛋"的问题：你无法运行 `TestGenerateModels` 重新生成代码，因为项目无法编译通过。

### 解决方案

`WithGoBuildDirective(gormcngen.DirectiveSkipGenerate)` 会在生成文件中添加构建约束：

```go
//go:build !gormcngen_generate
```

这会告诉 Go：

- **标准编译** (`go build ./...`)：生成文件正常编译
- **重新生成** (`go test -tags=gormcngen_generate`)：生成文件被**跳过**，允许 `TestGenerateModels` 运行并重新生成代码

### 使用方法

**在测试文件中：** 首行的构建约束让 `go test ./...` 不会改写生成文件，避免其他包正好在读它；只有执行 `go generate` 时才重新生成。

```go
//go:build gormcngen_generate || generate

package models

//go:generate go test -run ^TestGenerateModels$ -tags=gormcngen_generate
func TestGenerateModels(t *testing.T) {
    // ... 配置 ...
    cfg := gormcngen.NewConfigs(models, options, absPath)
    cfg.WithGoBuildDirective(gormcngen.DirectiveSkipGenerate)  // 添加这一行
    cfg.Gen()
}
```

**当模型变更导致编译问题时：**

```bash
# 跳过过时的生成文件并重新生成
go generate ./...
# 等价于：
go test -run '^TestGenerateModels$' -tags=gormcngen_generate ./internal/models
```

### 默认设置

这条构建指令默认开启。gormcngen 的示例仍然显式写上 `WithGoBuildDirective(gormcngen.DirectiveSkipGenerate)`，让读者看清这项设置。不需要构建约束时用 `WithNoBuildDirective()` 关闭。

---

## 高级功能

### 支持的字段写法

gormcngen 用 GORM 默认命名策略解析列名，并保留 `gorm:"column:..."` 标签指定的名字。如果应用使用自定义命名策略，请用标签明确标注列名。

| 结构体里的字段                                                                   | 生成的列字段                                                                               |
| -------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------ |
| 匿名嵌入字段，如 `gorm.Model`                                                    | 展开成 `ID`、`CreatedAt` 等，和直接写在结构体里一样                                        |
| 具名嵌入字段，如 `` Contact Contact `gorm:"embedded;embeddedPrefix:contact_"` `` | 字段名前加上外层名字：`ContactName` → `contact_name`，经由 `c.Contact.Name` 取值           |
| 关联关系，如 `Profile Profile` / `Card *Card`                                    | 跳过，数据在另一张表里                                                                     |
| 序列化存储，如 `` Tags []Tag `gorm:"serializer:json"` ``                         | 一列，Go 类型不变：`ColumnName[[]Tag]`                                                     |
| 泛型字段，如 `datatypes.JSONType[Meta]`，其中 `Meta` 定义在同一个包              | `ColumnName[datatypes.JSONType[Meta]]`。对于其他包的类型实参，生成器根据导入路径推断包名。 |

多个字段指向同一数据库列时，生成器沿用 GORM 选定的字段。例如模型内嵌 `gorm.Model` 并自行声明字符串主键 `ID`，生成的 `ID` 列采用字符串类型。

### 嵌套列结构

内嵌结构体的列默认平铺。设置 `WithNestedColumns(true)` 后，它们按模型里的字段名分组，列的写法就跟模型的写法一致。以这个模型为例：

```go
type Contact struct {
    Phone   string
    Mailbox string
}

type Coach struct {
    gorm.Model
    Name    string
    Contact Contact  `gorm:"embedded;embeddedPrefix:contact_"`
    Backup  *Contact `gorm:"embedded;embeddedPrefix:backup_"`
}
```

在生成测试里设置选项，它对同一批的每个模型都生效：

```go
options := gormcngen.NewOptions().WithNestedColumns(true)
gormcngen.NewConfigs([]any{&Coach{}}, options, absPath).Gen()
```

生成的列结构体跟模型的形状一致：

```go
type CoachColumns struct {
    gormcnm.ColumnOperationClass
    Model struct {
        ID        gormcnm.ColumnName[uint]
        CreatedAt gormcnm.ColumnName[time.Time]
        UpdatedAt gormcnm.ColumnName[time.Time]
        DeletedAt gormcnm.ColumnName[gorm.DeletedAt]
    }
    Name    gormcnm.ColumnName[string]
    Contact struct {
        Phone   gormcnm.ColumnName[string]
        Mailbox gormcnm.ColumnName[string]
    }
    Backup struct {
        Phone   gormcnm.ColumnName[string]
        Mailbox gormcnm.ColumnName[string]
    }
}
```

在查询里使用这些分组，注释里对照平铺时的名字：

```go
cols := (&Coach{}).Columns()
cols.Model.ID      // id，平铺时是 cols.ID
cols.Contact.Phone // contact_phone，平铺时是 cols.ContactPhone
cols.Backup.Phone  // backup_phone，平铺时是 cols.BackupPhone，Backup 指针为空时同样可用

db.Where(cols.Contact.Phone.Eq("1002")).First(&coach)
```

内嵌结构体里再内嵌结构体时，分组里还有分组，如 `cols.Contact.Place.Street`。

已有项目开启这个选项时，使用平铺名字的代码要一起改。

### 嵌套列组的具名类型

启用嵌套列后，用 `WithNestedTypeNames` 为同一批次中指定的列组设置共享类型。键按字段声明的 Go 类型精确匹配，`*gorm.Model` 和 `gorm.Model` 需要分别配置。未登记的列组仍使用内联结构体。

引用 `reflect` 和 `gorm.io/gorm` 后，为这批列组指定类型名。

```go
options := gormcngen.NewOptions().WithNestedColumns(true)
models := []any{&Coach{}, &Assistant{}}
gormcngen.NewConfigs(models, options, absPath).
    WithNestedTypeNames(map[reflect.Type]string{
        reflect.TypeFor[gorm.Model](): "ModelColumns",
    }).
    Gen()
```

匿名字段 `gorm.Model` 会生成匿名字段 `ModelColumns`。可写 `cols.ModelColumns.ID`，提升字段没有歧义时也可写 `cols.ID`。[example4](internal/examples/example4) 里的具名字段 `Record gorm.Model` 会生成 `Record ModelColumns`，用 `cols.Record.ID` 访问。

各列组保留自己的数据库列名和前缀。两个 Go 类型共用一个配置名，或同一类型的列组需要不同字段时，`Gen()` 会触发 panic。手写代码也可以使用共享类型，包里没有代码再用它时，重新生成会把它移除。

### 多语言字段支持

生成时用 `gormcngen.NewOptions().WithUseTagName(true)` 开启标签命名，列结构体就会采用 `cnm` 指定的字段名。

```go
type Product struct {
    ID          uint          `gorm:"primaryKey"`
    Name        string        `gorm:"size:255;not null" cnm:"V产品名称"`
    Price       decimal.Decimal `gorm:"type:decimal(10,2)"`
    BrandID     uint          `gorm:"index"`
    CreatedAt   time.Time     `gorm:"autoCreateTime"`
    UpdatedAt   time.Time     `gorm:"autoUpdateTime"`
}
```

**生成结果：**

```go
type ProductColumns struct {
    gormcnm.ColumnOperationClass
    // 表中的列名和类型
    ID        gormcnm.ColumnName[uint]
    V产品名称   gormcnm.ColumnName[string]      // 由 cnm 标签命名，映射到 "name"
    Price     gormcnm.ColumnName[decimal.Decimal]
    BrandID   gormcnm.ColumnName[uint]
    CreatedAt gormcnm.ColumnName[time.Time]
    UpdatedAt gormcnm.ColumnName[time.Time]
}

func (c *Product) Columns() *ProductColumns {
    return c.TableColumns(gormcnm.NewPlainDecoration())
}

func (c *Product) TableColumns(decoration gormcnm.ColumnNameDecoration) *ProductColumns {
    return &ProductColumns{
        ID:        gormcnm.Cmn(c.ID, "id", decoration),
        V产品名称:   gormcnm.Cmn(c.Name, "name", decoration),
        Price:     gormcnm.Cmn(c.Price, "price", decoration),
        BrandID:   gormcnm.Cmn(c.BrandID, "brand_id", decoration),
        CreatedAt: gormcnm.Cmn(c.CreatedAt, "created_at", decoration),
        UpdatedAt: gormcnm.Cmn(c.UpdatedAt, "updated_at", decoration),
    }
}
```

**使用中文字段名进行查询：**

通过生成的中文字段别名，你可以使用母语编写查询语句：

```go
var product Product
var cls = product.Columns()

// 使用中文字段名查询 - 相同的数据库列，不同的 Go 字段名
if err := db.Where(cls.V产品名称.Eq("iPhone")).
    Where(cls.Price.Gte(decimal.NewFromInt(5000))).
    First(&product).Error; err != nil {
    return fmt.Errorf("find product: %w", err)
}

fmt.Println("找到产品:", product.Name)
return nil
```

这让开发者可以用母语编写更易读的代码，同时保持完整的类型安全和数据库兼容性。

### Go Generate 集成

`TestGenerateModels` 上方的 `//go:generate` 行让 `go generate` 带上 `gormcngen_generate` 标签重新生成代码。把它写进 Makefile，一条命令就能重新生成所有 models 包：

```makefile
generate:
	@go generate ./...
```

### 文件布局

每个 models 包固定三个文件：

| 文件                 | 内容                             |
| -------------------- | -------------------------------- |
| `models.go`          | 表模型，手写                     |
| `models.gen_test.go` | `TestGenerateModels`，生成逻辑   |
| `models.gen.go`      | 生成的列代码，首次生成时自动创建 |

不是表的结果行（如连表、聚合查询的结果）放在 `result.go`、`result.gen_test.go`（`TestGenerateResult`）和 `result.gen.go`，步骤相同。

## 🔗 配合 gormrepo 使用

将 **gormcngen** 与 **[gormrepo](https://github.com/yylego/gormrepo)** 配合使用，获得类型安全的 CRUD 操作。

### 快速预览

```go
repo := gormrepo.NewRepo(gormclass.Use(&Account{}))

// 类型安全查询
account, err := repo.With(ctx, db).First(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Username.Eq("alice"))
})
if err != nil {
    return err
}
fmt.Println(account.Username)

// 条件查询
accounts, err := repo.With(ctx, db).Find(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Age.Gte(18)).Where(cls.Age.Lte(65))
})
if err != nil {
    return err
}
fmt.Println(len(accounts))

// 类型安全更新
return repo.With(ctx, db).Updates(
    func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
        return db.Where(cls.ID.Eq(1))
    },
    func(cls *AccountColumns) map[string]any {
        return cls.Kw(cls.Age.Kv(26)).Kw(cls.Mailbox.Kv("alice@example.com")).AsMap()
    },
)
```

👉 查看 **[gormrepo](https://github.com/yylego/gormrepo)** 获取完整文档和更多示例。

---

## 演示程序

在克隆的 gormcngen 仓库根目录运行这些程序。各示例使用自己目录下的 Go `internal` 模型包。

### 基础查询

运行 `go run ./internal/demos/demo1x`。

```go
package main

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/yylego/gormcngen/internal/demos/demo1x/internal/models"
	"github.com/yylego/must"
	"github.com/yylego/neatjson/neatjsons"
	"github.com/yylego/rese"
	"github.com/yylego/zaplog"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	dsn := fmt.Sprintf("file:db-%s?mode=memory&cache=shared", uuid.New().String())
	db := rese.P1(gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}))
	defer rese.F0(rese.P1(db.DB()).Close)

	must.Done(db.AutoMigrate(&models.Student{}))
	must.Done(db.Create([]*models.Student{
		{
			Name:  "Alice",
			Grade: 3,
		},
		{
			Name:  "Bob",
			Grade: 2,
		},
	}).Error)

	// 列名来自模型，值有类型检查
	cls := (&models.Student{}).Columns()

	var student models.Student
	must.Done(db.Where(cls.Name.Eq("Bob")).Where(cls.Grade.Gte(2)).First(&student).Error)
	// SELECT * FROM `students` WHERE name="Bob" AND grade>=2 ORDER BY `students`.`id` LIMIT 1
	zaplog.SUG.Debug(neatjsons.S(student))

	must.Done(db.Model(&student).Update(cls.Grade.Kv(3)).Error)
	// UPDATE `students` SET `grade`=3 WHERE `id` = 2
	zaplog.SUG.Debug(neatjsons.S(student))
}
```

⬆️ **源码：** [源码](internal/demos/demo1x/main.go)

### 连表查询

运行 `go run ./internal/demos/demo2x`。

```go
package main

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/yylego/gormcngen/internal/demos/demo2x/internal/models"
	"github.com/yylego/gormcnm"
	"github.com/yylego/must"
	"github.com/yylego/neatjson/neatjsons"
	"github.com/yylego/rese"
	"github.com/yylego/zaplog"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	dsn := fmt.Sprintf("file:db-%s?mode=memory&cache=shared", uuid.New().String())
	db := rese.P1(gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}))
	defer rese.F0(rese.P1(db.DB()).Close)

	must.Done(db.AutoMigrate(&models.Student{}, &models.Score{}))
	alice := &models.Student{
		Name: "Alice",
	}
	bob := &models.Student{
		Name: "Bob",
	}
	must.Done(db.Create([]*models.Student{alice, bob}).Error)
	must.Done(db.Create([]*models.Score{
		{
			StudentID: alice.ID,
			Subject:   "Math",
			Points:    95,
		},
		{
			StudentID: alice.ID,
			Subject:   "Art",
			Points:    55,
		},
		{
			StudentID: bob.ID,
			Subject:   "Math",
			Points:    80,
		},
	}).Error)

	// TableColumns() 给出 "students.name" 这样带表名的列，每个别名都指向结果行的列
	student := &models.Student{}
	studentColumns := student.TableColumns(gormcnm.NewTableDecoration(student.TableName()))
	score := &models.Score{}
	scoreColumns := score.TableColumns(gormcnm.NewTableDecoration(score.TableName()))
	res := (&models.StudentScore{}).Columns()

	var rows []*models.StudentScore
	must.Done(db.Table(student.TableName()).
		Select(studentColumns.Merge(
			studentColumns.Name.AsName(res.StudentName),
			scoreColumns.Subject.AsName(res.Subject),
			scoreColumns.Points.AsName(res.Points),
		)).
		Joins(studentColumns.LEFTJOIN(score.TableName()).On(scoreColumns.StudentID.OnEq(studentColumns.ID))).
		Where(scoreColumns.Points.Gte(60)).
		Order(scoreColumns.Points.Desc()).
		Scan(&rows).Error)
	// SELECT students.name as student_name, scores.subject as subject, scores.points as points FROM `students`
	// LEFT JOIN scores ON scores.student_id=students.id WHERE scores.points>=60 ORDER BY scores.points DESC
	zaplog.SUG.Debug(neatjsons.S(rows))
}
```

⬆️ **源码：** [源码](internal/demos/demo2x/main.go)

## 示例

从简单到复杂，每个例子只讲一件事：

- [example1](internal/examples/example1)：基础用法，生成的列与用字符串写列名的 GORM 写法对比
- [example2](internal/examples/example2)：AND / OR 条件、排序和更新
- [example3](internal/examples/example3)：用 `cnm` 标签起中文字段名，并自定义接收者名称
- [example4](internal/examples/example4)：嵌套列结构、共用的 `ModelColumns`，以及关联字段
- [example5](internal/examples/example5)：用 `TableColumns()` 连表查询，结果行同样有生成的列定义

## 关联项目

探索完整的 GORM 生态系统集成包：

### 核心生态

- **[gormcnm](https://github.com/yylego/gormcnm)** - GORM 基础层，提供类型安全的列操作和条件构建
- **[gormcngen](https://github.com/yylego/gormcngen)** - 使用 AST 的代码生成，实现类型安全的 GORM 操作（当前项目）
- **[gormrepo](https://github.com/yylego/gormrepo)** - 仓储模式实现，遵循 GORM 最佳实践
- **[gormmom](https://github.com/yylego/gormmom)** - 检查用母语写字段的 GORM 模型，确保数据库里的名字合规
- **[gormzhcn](https://github.com/yylego/gormzhcn)** - 完整的 GORM 中文编程接口

每个包针对 GORM 开发的不同方面，从本地化到类型安全和代码生成。

---

<!-- TEMPLATE (ZH) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 许可证类型

MIT 许可证 - 详见 [LICENSE](LICENSE)。

---

## 💬 联系与反馈

非常欢迎贡献代码！报告 BUG、建议功能、贡献代码：

- 🐛 **问题报告？** 在 GitHub 上提交问题并附上重现步骤
- 💡 **新颖思路？** 创建 issue 讨论
- 📖 **文档疑惑？** 报告问题，帮助我们完善文档
- 🚀 **需要功能？** 分享使用场景，帮助理解需求
- ⚡ **性能瓶颈？** 报告慢操作，协助解决性能问题
- 🔧 **配置困扰？** 询问复杂设置的相关问题
- 📢 **关注进展？** 关注仓库以获取新版本和功能
- 🌟 **成功案例？** 分享这个包如何改善工作流程
- 💬 **反馈意见？** 欢迎提出建议和意见

---

## 🔧 代码贡献

新代码贡献，请遵循此流程：

1. **Fork**：在 GitHub 上 Fork 仓库（使用网页界面）
2. **克隆**：克隆 Fork 的项目（`git clone https://github.com/yourname/repo-name.git`）
3. **导航**：进入克隆的项目（`cd repo-name`）
4. **分支**：创建功能分支（`git checkout -b feature/xxx`）
5. **编码**：实现您的更改，并给主要用法写测试
6. **测试**：（Golang 项目）确保测试通过（`go test ./...`）并遵循 Go 代码风格约定
7. **文档**：面向用户的更改需要更新文档
8. **暂存**：暂存更改（`git add .`）
9. **提交**：提交更改（`git commit -m "Add feature xxx"`）
10. **推送**：推送到分支（`git push origin feature/xxx`）
11. **PR**：在 GitHub 上打开 Merge Request（在 GitHub 网页上）并提供详细描述

请确保测试通过并包含相关的文档更新。

---

## 🌟 项目支持

非常欢迎通过提交 Merge Request 和报告问题来贡献此项目。

**项目支持：**

- ⭐ **给予星标**如果项目对您有帮助
- 🤝 **分享项目**给团队成员和（golang）编程朋友
- 📝 **撰写博客**关于开发工具和工作流程 - 我们提供写作支持
- 🌟 **加入生态** - 致力于支持开源和（golang）开发场景

**祝你用这个包编程愉快！** 🎉🎉🎉

<!-- TEMPLATE (ZH) CLOSE: STANDARD PROJECT FOOTER -->
