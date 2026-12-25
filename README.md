<!-- TEMPLATE (EN) BEGIN: BADGES -->

[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/gormcngen/release.yml?branch=main&label=BUILD)](https://github.com/yylego/gormcngen/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/gormcngen)](https://pkg.go.dev/github.com/yylego/gormcngen)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/gormcngen/main.svg)](https://coveralls.io/github/yylego/gormcngen?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.27%2B-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/gormcngen.svg)](https://github.com/yylego/gormcngen/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/gormcngen)](https://goreportcard.com/report/github.com/yylego/gormcngen)

<!-- TEMPLATE (EN) CLOSE: BADGES -->

# gormcngen

`gormcngen`: Provides a Columns() Function to Retrieve Column Names from GORM Models

Like `MyBatis Plus` in the Java ecosystem, which allows developers to get column names using expressions like `Example::getName`.

Like `SQLAlchemy` in the Python ecosystem, which exposes mapped columns as class attributes, such as `Example.name`.

`gormcngen` also brings **type-safe** column referencing to Go models.

---

## Ecosystem

![GORM Type-Safe Ecosystem](https://github.com/yylego/gormcnm/raw/main/assets/gormcnm-ecosystem.svg)

---

<!-- TEMPLATE (EN) BEGIN: LANGUAGE NAVIGATION -->

## CHINESE README

[中文说明](README.zh.md)

<!-- TEMPLATE (EN) CLOSE: LANGUAGE NAVIGATION -->

---

## Language Ecosystem Comparison

| Language   | ORM           | Type-Safe Columns  | Example                                 |
| ---------- | ------------- | ------------------ | --------------------------------------- |
| **Java**   | MyBatis Plus  | `Example::getName` | `wrapper.eq(Example::getName, "alice")` |
| **Python** | SQLAlchemy    | `Example.name`     | `query.filter(Example.name == "alice")` |
| **Go**     | **GORMCNGEN** | `cls.Name.Eq()`    | `db.Where(cls.Name.Eq("alice"))`        |

---

## Installation

```bash
go get github.com/yylego/gormcngen
```

## Important Note

gormcngen runs from Go code. The examples place the generation logic in a test file and invoke it with `go generate`.

## Quick Start

### 1. Create Project Structure

Set up the basic project structure and create dedicated DIR to hold models and generated code:

```bash
# Create models DIR
mkdir -p internal/models
```

### 2. Define GORM Models

Define data models - gormcngen generates column access methods from these models:

Create `internal/models/models.go`:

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

### 3. Write Generation Logic

Write the code generation logic in the test file, configure generation options and set the models to process.

**Note**: In Go, using test files to generate source code is a common practice.

Create `internal/models/models.gen_test.go`:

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
    // The path of models.gen.go, the file next to this one. It gets created when it does not exist
    absPath := runtestpath.SrcPath(t)
    t.Log(absPath)

    // The default options fit gormrepo: exported AccountColumns, the recv "c", type check and TableColumns()
    options := gormcngen.NewOptions()

    // Define models to process
    models := []any{
        &Account{},
    }

    // Create config and generate
    cfg := gormcngen.NewConfigs(models, options, absPath)
    cfg.WithGoBuildDirective(gormcngen.DirectiveSkipGenerate)  // The default, written out to show it
    cfg.Gen()
}
```

`Gen()` does not touch handwritten files. It creates a missing file, fills a file with just the `package` line, and updates a file whose first line is `// Code generated using gormcngen. DO NOT EDIT.`. When the path points at a different file, such as `models.go` in place of `models.gen.go`, it panics and leaves the file as it is. Once the package does not declare a struct anymore, e.g. it has a new name, the next `Gen()` removes its old columns code from the generated file.

Once the file exists, you can also demand that it remains there, so a renamed test file gets noticed at once: `absPath := osmustexist.FILE(runtestpath.SrcPath(t))`, with `osmustexist` from `github.com/yylego/osexistpath`.

### 4. Execute Generation

Run the test to initiate code generation - the generated code gets auto written to the target file:

```bash
# Clean up dependencies
go mod tidy

# Generate from the project root, then check the result
go generate ./internal/models
go test ./internal/models
```

🎉 **Generation Complete!** The `models.gen.go` file now contains the generated column access methods.

The generated `models.gen.go` contains:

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

🚀 **Setup Complete!** You now have type-safe column access methods to work with models.

### 5. Use in Business Logic

Now when writing business code, you can use the generated type-safe column methods to build database queries:

```go
var account Account
cls := account.Columns()

// The column names come from the struct, and the values are type-checked
err := db.Where(cls.Username.Eq("alice")).
         Where(cls.Age.Gte(18)).
         Where(cls.IsActive.Eq(true)).
         First(&account).Error
```

### Generation Options

The defaults fit gormrepo, so most projects use `NewOptions()` as is and set just the options that change:

| Option                            | Default | Effect                                                                                           |
| --------------------------------- | ------- | ------------------------------------------------------------------------------------------------ |
| `WithExportedColumns(bool)`       | `true`  | Exported `AccountColumns` / unexported `accountColumns`                                          |
| `WithRecvName(string)`            | `"c"`   | Recv name of `Columns()` and `TableColumns()`                                                    |
| `WithTypeCheck(bool)`             | `true`  | Check column types at compile time, on the fields that a zero-value struct can read              |
| `WithTableColumns(bool)`          | `true`  | Generate `TableColumns(decoration)`; turning it off removes the generated one from the same file |
| `WithUseTagName(bool)`            | `false` | Name the fields through the `cnm` tag, e.g. Chinese field names                                  |
| `WithTagKeyName(string)`          | `"cnm"` | Tag name that holds the field names, needs `WithUseTagName(true)`                                |
| `WithExcludeUntaggedFields(bool)` | `false` | Skip fields without the tag, needs `WithUseTagName(true)`                                        |
| `WithEmbedColumnOperations(bool)` | `true`  | Embed `gormcnm.ColumnOperationClass`, giving `cls.Kw(...)` and the like                          |
| `WithMatchIgnoreExportable(bool)` | `true`  | Find the existing columns struct regardless of the case of its first rune                        |
| `WithColumnsMethod(bool)`         | `true`  | Add `Columns()` when the file does not have it yet                                               |
| `WithNestedColumns(bool)`         | `false` | Group the columns of embedded structs, e.g. `cols.Model.ID`                                      |

To share one named type among the nested groups, such as `ModelColumns`, set `WithNestedTypeNames` on the config, see [Named Types in Nested Columns](#named-types-in-nested-columns).

The generated heading includes the build constraint. Use `WithNoBuildDirective()` to keep a handwritten constraint that the file has.

```go
// Chinese field names through the cnm tag, with a custom recv
options := gormcngen.NewOptions().
    WithUseTagName(true).
    WithRecvName("one")

// Processing a batch of models
models := []any{&Account{}, &Product{}, &Item{}, &Client{}}
configs := gormcngen.NewConfigs(models, options, absPath)
configs.WithGoBuildDirective(gormcngen.DirectiveSkipGenerate)
configs.Gen()
```

## Build Directive (Solving Regeneration Problem)

When GORM models change (e.g., a field is deleted/renamed), the generated code in `models.gen.go` continues referencing the old field, causing compilation issues. This creates a "chicken and egg" situation: you can not run `TestGenerateModels` to regenerate the code because the project does not compile.

### The Solution

`WithGoBuildDirective(gormcngen.DirectiveSkipGenerate)` adds a build constraint to the generated file:

```go
//go:build !gormcngen_generate
```

This tells Go:

- **Standard build** (`go build ./...`): The generated file compiles fine
- **Regeneration** (`go test -tags=gormcngen_generate`): The generated file is **skipped**, allowing `TestGenerateModels` to run and regenerate the code

### Usage

**In the test file:** the first line keeps `go test ./...` from rewriting the generated file while the build of a different package reads it; the code gets regenerated just on `go generate`.

```go
//go:build gormcngen_generate || generate

package models

//go:generate go test -run ^TestGenerateModels$ -tags=gormcngen_generate
func TestGenerateModels(t *testing.T) {
    // ... configuration ...
    cfg := gormcngen.NewConfigs(models, options, absPath)
    cfg.WithGoBuildDirective(gormcngen.DirectiveSkipGenerate)  // Add this line
    cfg.Gen()
}
```

**When schema changes cause compilation issues:**

```bash
# This skips the outdated generated file and regenerates it
go generate ./...
# Same as:
go test -run '^TestGenerateModels$' -tags=gormcngen_generate ./internal/models
```

### Default Setting

The directive is on in the default options. Each example in this project writes `WithGoBuildDirective(gormcngen.DirectiveSkipGenerate)` to show the setting. Use `WithNoBuildDirective()` to generate files without the build constraint.

---

## Advanced Features

### Supported Field Shapes

gormcngen resolves column names with the default `NamingStrategy` of GORM and preserves names set in a `gorm:"column:..."` tag. Set explicit column tags when the app uses custom naming.

| Field in the struct                                                                   | Generated column field                                                                                                              |
| ------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------- |
| Anonymous embedding, e.g. `gorm.Model`                                                | Expands into `ID`, `CreatedAt`, ... as if declared inline                                                                           |
| Named embedding, e.g. `` Contact Contact `gorm:"embedded;embeddedPrefix:contact_"` `` | Gets the field name in front: `ContactName` → `contact_name`, read through `c.Contact.Name`                                         |
| Association, e.g. `Profile Profile` / `Card *Card`                                    | Skipped, since the data sits in a separate table                                                                                    |
| Serialized value, e.g. `` Tags []Tag `gorm:"serializer:json"` ``                      | One column of the same Go type: `ColumnName[[]Tag]`                                                                                 |
| Generic field, e.g. `datatypes.JSONType[Meta]` with `Meta` in the same package        | `ColumnName[datatypes.JSONType[Meta]]`. When `Meta` comes from a different package, its package name is taken from the import path. |

When multiple fields map to one database column, generation uses the field that GORM picks. A struct that embeds `gorm.Model` and declares its own string `ID` generates the string column once.

### Nested Columns

The columns of embedded structs come out flat as the default. With `WithNestedColumns(true)` each embedded struct gets its own group, named through its field, so the columns read the same as the struct. Take this struct:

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

Set the option in the generation test. It takes effect on the whole batch:

```go
options := gormcngen.NewOptions().WithNestedColumns(true)
gormcngen.NewConfigs([]any{&Coach{}}, options, absPath).Gen()
```

The generated columns struct has the same shape as `Coach`:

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

Use the groups in queries, with the flat names next to them:

```go
cols := (&Coach{}).Columns()
cols.Model.ID      // id, flat: cols.ID
cols.Contact.Phone // contact_phone, flat: cols.ContactPhone
cols.Backup.Phone  // backup_phone, flat: cols.BackupPhone, with a blank Backup too

db.Where(cols.Contact.Phone.Eq("1002")).First(&coach)
```

A struct embedded inside an embedded struct becomes a group inside a group, e.g. `cols.Contact.Place.Street`.

Turning it on in an existing project means changing the code that uses the flat names.

### Named Types in Nested Columns

With nested columns enabled, use `WithNestedTypeNames` on the batch to give selected column groups a shared Go type. The map matches the exact Go type of the field, so `*gorm.Model` and `gorm.Model` need separate names. Groups not in the map keep inline structs.

With `reflect` and `gorm.io/gorm` imported, pass the type names to the batch.

```go
options := gormcngen.NewOptions().WithNestedColumns(true)
models := []any{&Coach{}, &Assistant{}}
gormcngen.NewConfigs(models, options, absPath).
    WithNestedTypeNames(map[reflect.Type]string{
        reflect.TypeFor[gorm.Model](): "ModelColumns",
    }).
    Gen()
```

An anonymous `gorm.Model` becomes an embedded `ModelColumns`. Use `cols.ModelColumns.ID`. Go also promotes `cols.ID` when the name has no conflict. In [example4](internal/examples/example4), the named `Record gorm.Model` field becomes `Record ModelColumns`, accessed with `cols.Record.ID`.

Each group keeps its database column names and prefixes. `Gen()` panics if two Go types share one configured name or if groups of the same type need different column fields. Handwritten code can use the shared type too, and regeneration removes the type once nothing in the package uses it.

### Multi-Language Field Support

Generate with `gormcngen.NewOptions().WithUseTagName(true)` to use the `cnm` tag as the field name in the columns struct.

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

**Generated Result:**

```go
type ProductColumns struct {
    gormcnm.ColumnOperationClass
    // Column names and types in the table
    ID       gormcnm.ColumnName[uint]
    V产品名称   gormcnm.ColumnName[string]           // Name taken from the cnm tag, maps to "name"
    Price    gormcnm.ColumnName[decimal.Decimal]
    BrandID  gormcnm.ColumnName[uint]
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

**Using Chinese Field Names in Queries:**

With the generated Chinese aliases, you can write queries using native language:

```go
var product Product
var cls = product.Columns()

// Search with Chinese field names - same database column, different Go field name
if err := db.Where(cls.V产品名称.Eq("iPhone")).
    Where(cls.Price.Gte(decimal.NewFromInt(5000))).
    First(&product).Error; err != nil {
    return fmt.Errorf("find product: %w", err)
}

fmt.Println("Found product:", product.Name)
return nil
```

This allows developers to write more readable code in native language while maintaining complete type protection and database support.

### Go Generate Integration

The `//go:generate` line above `TestGenerateModels` lets `go generate` regenerate the code, with the `gormcngen_generate` tag set. Put it in the Makefile so that one command regenerates each models package:

```makefile
generate:
	@go generate ./...
```

### File Layout

Each models package keeps the same three files:

| File                 | Content                                                |
| -------------------- | ------------------------------------------------------ |
| `models.go`          | Table models, handwritten                              |
| `models.gen_test.go` | `TestGenerateModels`, the generation logic             |
| `models.gen.go`      | Generated column code, created on the first generation |

Result rows that are not tables (such as join / aggregate results) go in `result.go`, `result.gen_test.go` (`TestGenerateResult`) and `result.gen.go`, using the same steps.

## 🔗 Using with gormrepo

Combine **gormcngen** with **[gormrepo](https://github.com/yylego/gormrepo)** to get type-safe CRUD operations.

### Quick Preview

```go
repo := gormrepo.NewRepo(gormclass.Use(&Account{}))

// Type-safe queries
account, err := repo.With(ctx, db).First(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Username.Eq("alice"))
})
if err != nil {
    return err
}
fmt.Println(account.Username)

// Find with conditions
accounts, err := repo.With(ctx, db).Find(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Age.Gte(18)).Where(cls.Age.Lte(65))
})
if err != nil {
    return err
}
fmt.Println(len(accounts))

// Type-safe updates
return repo.With(ctx, db).Updates(
    func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
        return db.Where(cls.ID.Eq(1))
    },
    func(cls *AccountColumns) map[string]any {
        return cls.Kw(cls.Age.Kv(26)).Kw(cls.Mailbox.Kv("alice@example.com")).AsMap()
    },
)
```

👉 See **[gormrepo](https://github.com/yylego/gormrepo)** to get complete documentation and more examples.

---

## Demos

Run these programs from the cloned gormcngen repo. Each uses models in its own Go `internal` package.

### Basic Lookup

Run `go run ./internal/demos/demo1x`.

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

	// The column names come from the struct and the values are type-checked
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

⬆️ **Source:** [Source](internal/demos/demo1x/main.go)

### Join Lookup

Run `go run ./internal/demos/demo2x`.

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

	// TableColumns() gives "students.name" and the like, and each alias points at a result column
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

⬆️ **Source:** [Source](internal/demos/demo2x/main.go)

## Examples

From simple to complex, each one on its own topic:

- [example1](internal/examples/example1): the basics, the generated columns next to GORM with column strings
- [example2](internal/examples/example2): AND / OR conditions, ordering and updates
- [example3](internal/examples/example3): Chinese field names through the `cnm` tag, with a custom recv name
- [example4](internal/examples/example4): nested columns with the shared `ModelColumns`, and associations
- [example5](internal/examples/example5): a join with `TableColumns()`, and the result row with generated columns too

## Related Projects

Explore the complete GORM ecosystem with these integrated packages:

### Core Ecosystem

- **[gormcnm](https://github.com/yylego/gormcnm)** - GORM foundation providing type-safe columns and condition builders
- **[gormcngen](https://github.com/yylego/gormcngen)** - Code generation using AST enabling type-safe GORM operations (this project)
- **[gormrepo](https://github.com/yylego/gormrepo)** - Repo pattern implementation with GORM best practices
- **[gormmom](https://github.com/yylego/gormmom)** - Checks that GORM structs with native language fields give database-safe names
- **[gormzhcn](https://github.com/yylego/gormzhcn)** - Complete Chinese programming interface with GORM

Each package targets different aspects of GORM development, from localization to type protection and code generation.

---

<!-- TEMPLATE (EN) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 License

MIT License - see [LICENSE](LICENSE).

---

## 💬 Contact & Feedback

Contributions are welcome! Report bugs, suggest features, and contribute code:

- 🐛 **Mistake reports?** Open an issue on GitHub with reproduction steps
- 💡 **Fresh ideas?** Create an issue to discuss
- 📖 **Documentation confusing?** Report it so we can improve
- 🚀 **Need new features?** Share the use cases to help us understand requirements
- ⚡ **Performance issue?** Help us optimize through reporting slow operations
- 🔧 **Configuration problem?** Ask questions about complex setups
- 📢 **Follow project progress?** Watch the repo to get new releases and features
- 🌟 **Success stories?** Share how this package improved the workflow
- 💬 **Feedback?** We welcome suggestions and comments

---

## 🔧 Development

New code contributions, follow this process:

1. **Fork**: Fork the repo on GitHub (using the webpage UI).
2. **Clone**: Clone the forked project (`git clone https://github.com/yourname/repo-name.git`).
3. **Navigate**: Navigate to the cloned project (`cd repo-name`)
4. **Branch**: Create a feature branch (`git checkout -b feature/xxx`).
5. **Code**: Implement the changes, with tests on the main use cases
6. **Testing**: (Golang project) Ensure tests pass (`go test ./...`) and follow Go code style conventions
7. **Documentation**: Update documentation to support client-facing changes
8. **Stage**: Stage changes (`git add .`)
9. **Commit**: Commit changes (`git commit -m "Add feature xxx"`)
10. **Push**: Push to the branch (`git push origin feature/xxx`).
11. **PR**: Open a merge request on GitHub (on the GitHub webpage) with detailed description.

Please ensure tests pass and include relevant documentation updates.

---

## 🌟 Support

Welcome to contribute to this project via submitting merge requests and reporting issues.

**Project Support:**

- ⭐ **Give GitHub stars** if this project helps you
- 🤝 **Share with teammates** and (golang) programming friends
- 📝 **Write tech blogs** about development tools and workflows - we provide content writing support
- 🌟 **Join the ecosystem** - committed to supporting open source and the (golang) development scene

**Have Fun Coding with this package!** 🎉🎉🎉

<!-- TEMPLATE (EN) CLOSE: STANDARD PROJECT FOOTER -->
