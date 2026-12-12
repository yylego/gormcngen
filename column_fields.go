package gormcngen

import (
	"fmt"
	"reflect"

	"github.com/yylego/erero"
	"github.com/yylego/must"
	"github.com/yylego/printgo"
)

// columnField is a field of the columns struct: a column when goType is set, otherwise a group holding the columns of an embedded struct
// columnField 是列结构体里的一个字段：有 goType 的是列，没有的是分组，里面放内嵌结构体的各列
type columnField struct {
	name       string       // Field name in the columns struct // 列结构体里的字段名
	goType     string       // Column type such as gormcnm.ColumnName[string], blank in a group // 列的类型，分组时为空
	value      string       // Go expression that sets the column, blank in a group // 给列赋值的 Go 表达式，分组时为空
	fieldPath  string       // Struct field it comes from, shown in conflict messages // 来自模型的哪个字段，重名报错时写明
	fields     columnFields // Fields inside the group, blank in a column // 分组里的字段，列没有这一项
	sharedName string       // Name of the shared type, blank when the group is inline // 共用类型的名字，内联时为空
	embedded   bool         // The group embeds its shared type with no field name // 分组匿名嵌入共用类型，不写字段名
}

// columnFields keeps the fields in the sequence that the struct declares
// columnFields 按模型里的顺序保存各字段
type columnFields []columnField

// add puts a column at its path; when a column sits there before it, add gives the field path of that one and false
// add 按路径存放列；路径上先有别的列时，返回那一列来自哪个字段和 false
func (fields *columnFields) add(path []string, column columnField) (string, bool) {
	name := path[0]
	for i := range *fields {
		field := &(*fields)[i]
		if field.name != name {
			continue
		}
		if len(path) == 1 || field.goType != "" {
			return field.fieldPath, false
		}
		return field.fields.add(path[1:], column)
	}
	if len(path) == 1 {
		column.name = name
		*fields = append(*fields, column)
		return "", true
	}
	*fields = append(*fields, columnField{
		name:      name,
		fieldPath: column.fieldPath,
	})
	return (*fields)[len(*fields)-1].fields.add(path[1:], column)
}

// writeAssignments writes one assignment line to each column, e.g. cols.Contact.Phone = ...
// writeAssignments 每列写一行赋值，如 cols.Contact.Phone = ...
func (fields columnFields) writeAssignments(ptx *printgo.PTX, target string) {
	for _, field := range fields {
		name := target + "." + field.name
		if field.goType != "" {
			ptx.Println("\t" + name + " = " + field.value)
			continue
		}
		field.fields.writeAssignments(ptx, name)
	}
}

// writeDeclarations writes the fields of the columns struct.
// writeDeclarations 写出列结构体的各个字段。
func (fields columnFields) writeDeclarations(ptx *printgo.PTX, indent string) {
	for _, field := range fields {
		if field.goType != "" {
			ptx.Println(indent, field.name, field.goType)
			continue
		}
		if field.sharedName != "" {
			if field.embedded {
				ptx.Println(indent, field.sharedName)
			} else {
				ptx.Println(indent, field.name, field.sharedName)
			}
			continue
		}
		ptx.Println(indent, field.name, "struct {")
		field.fields.writeDeclarations(ptx, indent+"\t")
		ptx.Println(indent + "}")
	}
}

// assignSharedNames gives each group the shared type name registered with the Go type of its embedded field, and collects the shared types into nested.
// The path is where the fields sit in the struct, shown in conflict messages; reserved is a field name that is taken, blank when there is none.
//
// assignSharedNames 按嵌入字段的 Go 类型给各个分组取登记好的共用类型名，并把这些共用类型收集到 nested。
// path 是这些字段在模型里的位置，冲突报错时写明；reserved 是已被占用的字段名，没有时为空。
func (fields columnFields) assignSharedNames(structType reflect.Type, path string, names map[reflect.Type]string, nested *[]nestedType, reserved string) {
	used := make(map[string]string, len(fields)+1)
	if reserved != "" {
		used[reserved] = reserved
	}
	for i := range fields {
		field := &fields[i]
		fieldPath := path + "." + field.name
		if len(field.fields) != 0 {
			structField, ok := structType.FieldByName(field.name)
			must.True(ok)
			field.sharedName = names[structField.Type]
			field.embedded = field.sharedName != "" && structField.Anonymous

			baseType := structField.Type
			if baseType.Kind() == reflect.Pointer {
				baseType = baseType.Elem()
			}
			field.fields.assignSharedNames(baseType, fieldPath, names, nested, "")
			if field.sharedName != "" {
				ptx := printgo.NewPTX()
				field.fields.writeDeclarations(ptx, "\t")
				*nested = append(*nested, nestedType{
					name:       field.sharedName,
					structType: structField.Type,
					fieldPath:  fieldPath,
					code:       fmt.Sprintf("type %s struct {\n%s}", field.sharedName, ptx.String()),
				})
			}
			if field.embedded {
				field.name = field.sharedName
			}
		}
		if previous, ok := used[field.name]; ok {
			panic(erero.Errorf("nested columns at %s conflict with %s: generated field %s occurs twice", fieldPath, previous, field.name))
		}
		used[field.name] = fieldPath
	}
}
