// Package gormcngen: Configuration options used in intelligent code generation actions
// Manages fine-grained aspects of AST-based code generation process
// Supports various generation modes, tag handling, and output customization
//
// gormcngen: 智能代码生成行为的配置选项
// 提供对基于 AST 代码生成过程的精细控制
// 支持各种生成模式、标签处理和输出自定义
package gormcngen

// Options manages fine-grained aspects of code generation actions
// The defaults give what gormrepo needs: exported StudentColumns, the recv "c", type-checked columns and TableColumns()
//
// Options 配置代码生成的各个方面
// 默认值就是 gormrepo 需要的那一套：导出的 StudentColumns、接收者 "c"、带类型检查的列和 TableColumns()
type Options struct {
	exportedColumns       bool   // Generate exported columns struct. // 是否生成导出的列结构体
	useTagName            bool   // Use tag names as field names. // 是否使用标签名作为字段名
	tagKeyName            string // Tag that stores field names. // 存储字段名的标签键
	excludeUntaggedFields bool   // Skip fields without tags. // 是否跳过没有标签的字段
	recvName              string // Recv name of Columns() and TableColumns(). // Columns() 和 TableColumns() 的接收者名称
	typeCheck             bool   // Check column types against struct fields. // 是否核对列类型与结构体字段一致
	embedColumnOperations bool   // Embed ColumnOperationClass. // 是否嵌入 ColumnOperationClass
	matchIgnoreExportable bool   // Ignore the exportable-case when matching. // 匹配时是否忽略导出性
	tableColumns          bool   // Generate TableColumns(). // 是否生成 TableColumns()
	columnsMethod         bool   // Add Columns() when missing. // 文件里缺 Columns() 时是否新增
}

// NewOptions creates Options with the defaults that fit gormrepo
// NewOptions 创建 Options，默认值适配 gormrepo
func NewOptions() *Options {
	return &Options{
		exportedColumns:       true,
		useTagName:            false,
		tagKeyName:            "",
		excludeUntaggedFields: false,
		recvName:              "c",
		typeCheck:             true,
		embedColumnOperations: true,
		matchIgnoreExportable: true,
		tableColumns:          true,
		columnsMethod:         true,
	}
}

// WithExportedColumns sets if the generated columns struct is exported, e.g. StudentColumns vs studentColumns
// WithExportedColumns 设置生成的列结构体是否导出，如 StudentColumns 或 studentColumns
func (o *Options) WithExportedColumns(exportedColumns bool) *Options {
	o.exportedColumns = exportedColumns
	return o
}

// WithUseTagName sets if the struct tag gives the field names of the columns struct, see WithTagKeyName
// WithUseTagName 设置是否用结构体标签给列结构体的字段命名，标签键见 WithTagKeyName
func (o *Options) WithUseTagName(useTagName bool) *Options {
	o.useTagName = useTagName
	return o
}

// WithTagKeyName sets the tag name that holds the field names, "cnm" when blank
// WithTagKeyName 设置存放字段名的标签键，为空时用 "cnm"
func (o *Options) WithTagKeyName(tagKeyName string) *Options {
	o.tagKeyName = tagKeyName
	return o
}

// WithExcludeUntaggedFields sets if fields without the tag get skipped, works with WithUseTagName
// WithExcludeUntaggedFields 设置是否跳过没有标签的字段，配合 WithUseTagName 使用
func (o *Options) WithExcludeUntaggedFields(excludeUntaggedFields bool) *Options {
	o.excludeUntaggedFields = excludeUntaggedFields
	return o
}

// WithRecvName sets the recv name of Columns() and TableColumns(), e.g. "c" gives func (c *Student) Columns()
// The type check and TableColumns() read the fields through it, so both need a non-blank one
//
// WithRecvName 设置 Columns() 和 TableColumns() 的接收者名称，如 "c" 生成 func (c *Student) Columns()
// 类型检查和 TableColumns() 要经由它读字段，所以需要非空的接收者名称
func (o *Options) WithRecvName(recvName string) *Options {
	o.recvName = recvName
	return o
}

// WithTypeCheck sets if gormcnm.Cnm checks at compile time that each column type matches its struct field
// Without it the columns are plain names, e.g. ID: "id"
//
// WithTypeCheck 设置是否通过 gormcnm.Cnm 在编译期核对列类型与结构体字段一致
// 不开时列是普通的字符串名，如 ID: "id"
func (o *Options) WithTypeCheck(typeCheck bool) *Options {
	o.typeCheck = typeCheck
	return o
}

// WithEmbedColumnOperations sets if the columns struct embeds gormcnm.ColumnOperationClass, giving cls.Kw(...) and the like
// WithEmbedColumnOperations 设置列结构体是否嵌入 gormcnm.ColumnOperationClass，以便使用 cls.Kw(...) 等方法
func (o *Options) WithEmbedColumnOperations(embedColumnOperations bool) *Options {
	o.embedColumnOperations = embedColumnOperations
	return o
}

// WithMatchIgnoreExportable sets if finding an existing columns struct ignores the case of its first rune
// WithMatchIgnoreExportable 设置查找已有的列结构体时是否忽略首字母大小写
func (o *Options) WithMatchIgnoreExportable(matchIgnoreExportable bool) *Options {
	o.matchIgnoreExportable = matchIgnoreExportable
	return o
}

// WithTableColumns sets if TableColumns(decoration) gets generated, which gormrepo uses to put the table name in front of each column
// With it, Columns() goes through TableColumns() with the plain decoration
//
// WithTableColumns 设置是否生成 TableColumns(decoration)，gormrepo 用它给每一列加上表名前缀
// 打开时 Columns() 经由 TableColumns() 并传入不加修饰的装饰器
func (o *Options) WithTableColumns(tableColumns bool) *Options {
	o.tableColumns = tableColumns
	return o
}

// WithColumnsMethod sets if Columns() gets added when the file does not have it yet; an existing one gets updated regardless
// WithColumnsMethod 设置文件里还没有 Columns() 时是否新增；已有的不论怎样都会更新
func (o *Options) WithColumnsMethod(columnsMethod bool) *Options {
	o.columnsMethod = columnsMethod
	return o
}
