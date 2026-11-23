//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package main

import "github.com/energye/gpui/examples/internal/doc"

// uploadAPITable 桌面等价功能行（官方 52 逐名镜像）。
func uploadAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "accept", Type: "string | [AcceptObject](#acceptobject)", Default: "-", Desc: "接受上传的文件类型，详见 [input accept Att"},
		{Name: "action", Type: "string | (file) => Promise&lt;string>", Default: "-", Desc: "上传的地址"},
		{Name: "beforeUpload", Type: "(file: [RcFile](#rcfile), fileList: [RcFile[]]", Default: "-", Desc: "上传文件之前的钩子，参数为上传的文件，若返回 `false`"},
		{Name: "customRequest", Type: "( options: [RequestOptions](#request-options),", Default: "-", Desc: "通过覆盖默认的上传行为，可以自定义自己的上传实现"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string> |", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "data", Type: "object|(file) => object | Promise&lt;object>", Default: "-", Desc: "上传所需额外参数或返回上传额外参数的方法"},
		{Name: "defaultFileList", Type: "object\\[]", Default: "-", Desc: "默认已经上传的文件列表"},
		{Name: "directory", Type: "boolean", Default: "false", Desc: "支持上传文件夹（[caniuse](https://cani"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "是否禁用。对于自定义 Upload children 时，请"},
		{Name: "fileList", Type: "[UploadFile](#uploadfile)\\[]", Default: "-", Desc: "已经上传的文件列表（受控），使用此参数时，如果遇到 `onC"},
		{Name: "headers", Type: "object", Default: "-", Desc: "设置上传的请求头部，IE10 以上有效"},
		{Name: "iconRender", Type: "(file: UploadFile, listType?: UploadListType) ", Default: "-", Desc: "自定义显示 icon"},
		{Name: "isImageUrl", Type: "(file: UploadFile) => boolean", Default: "[(内部实现)](https", Desc: "自定义缩略图是否使用 &lt;img /> 标签进行显示"},
		{Name: "itemRender", Type: "(originNode: ReactElement, file: UploadFile, f", Default: "-", Desc: "自定义上传列表项"},
		{Name: "listType", Type: "string", Default: "`text`", Desc: "上传列表的内建样式，支持四种基本样式 `text`, `pi"},
		{Name: "maxCount", Type: "number", Default: "-", Desc: "限制上传数量。当为 1 时，始终用最新上传的文件代替当前文件"},
		{Name: "method", Type: "string", Default: "`post`", Desc: "上传请求的 http method"},
		{Name: "multiple", Type: "boolean", Default: "false", Desc: "是否支持多选文件，`ie10+` 支持。开启后按住 ctrl"},
		{Name: "name", Type: "string", Default: "`file`", Desc: "发到后台的文件参数名"},
		{Name: "openFileDialogOnClick", Type: "boolean", Default: "true", Desc: "点击打开文件对话框"},
		{Name: "pastable", Type: "boolean", Default: "false", Desc: "是否支持粘贴文件"},
		{Name: "previewFile", Type: "(file: File | Blob) => Promise&lt;dataURL: str", Default: "-", Desc: "自定义文件预览逻辑"},
		{Name: "progress", Type: "[ProgressProps](/components/progress-cn#api)（仅", Default: "{ strokeWidth:", Desc: "自定义进度条样式"},
		{Name: "showUploadList", Type: "boolean | { extra?: ReactNode | (file: UploadF", Default: "true", Desc: "是否展示文件列表, 可设为一个对象，用于单独设定 `extr"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProper", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对象或"},
		{Name: "withCredentials", Type: "boolean", Default: "false", Desc: "上传请求时是否携带 cookie"},
		{Name: "onChange", Type: "function", Default: "-", Desc: "上传文件改变时的回调，上传每个阶段都会触发该事件。详见 [o"},
		{Name: "onDrop", Type: "(event: React.DragEvent) => void", Default: "-", Desc: "当文件被拖入上传区域时执行的回调功能"},
		{Name: "onDownload", Type: "function(file): void", Default: "(跳转新标签页)", Desc: "点击下载文件时的回调，如果没有指定，则默认跳转到文件 url"},
		{Name: "onPreview", Type: "function(file)", Default: "-", Desc: "点击文件链接或预览图标时的回调"},
		{Name: "onRemove", Type: "function(file): boolean | Promise", Default: "-", Desc: "点击移除文件时的回调，返回值为 false 时不移除。支持返"},
		{Name: "RcFile:uid", Type: "string", Default: "-", Desc: "唯一标识符，不设置时会自动生成"},
		{Name: "RcFile:lastModifiedDate", Type: "date", Default: "-", Desc: "上次修改文件的日期和时间"},
		{Name: "UploadFile:crossOrigin", Type: "`'anonymous'` | `'use-credentials'` | `''`", Default: "-", Desc: "CORS 属性设置"},
		{Name: "UploadFile:name", Type: "string", Default: "-", Desc: "文件名"},
		{Name: "UploadFile:percent", Type: "number", Default: "-", Desc: "上传进度"},
		{Name: "UploadFile:status", Type: "`error` | `done` | `uploading` | `removed`", Default: "-", Desc: "上传状态，不同状态展示颜色也会有所不同"},
		{Name: "UploadFile:thumbUrl", Type: "string", Default: "-", Desc: "缩略图地址"},
		{Name: "UploadFile:uid", Type: "string", Default: "-", Desc: "唯一标识符，不设置时会自动生成"},
		{Name: "UploadFile:url", Type: "string", Default: "-", Desc: "下载地址"},
		{Name: "RequestOptions:action", Type: "string", Default: "-", Desc: "上传的地址"},
		{Name: "RequestOptions:data", Type: "Record<string, unknown>", Default: "-", Desc: "上传所需额外参数或返回上传额外参数的方法"},
		{Name: "RequestOptions:filename", Type: "string", Default: "-", Desc: "文件名"},
		{Name: "RequestOptions:file", Type: "[UploadFile](#uploadfile)", Default: "-", Desc: "文件信息"},
		{Name: "RequestOptions:withCredentials", Type: "boolean", Default: "-", Desc: "上传请求时是否携带 cookie"},
		{Name: "RequestOptions:headers", Type: "Record<string, string>", Default: "-", Desc: "上传的请求头部"},
		{Name: "RequestOptions:method", Type: "string", Default: "-", Desc: "上传请求的 http method"},
		{Name: "RequestOptions:onProgress", Type: "(event: object, file: UploadFile) => void", Default: "-", Desc: "上传进度回调"},
		{Name: "RequestOptions:onError", Type: "(event: object, body?: object) => void", Default: "-", Desc: "上传失败回调"},
		{Name: "RequestOptions:onSuccess", Type: "(body: object, fileOrXhr?: UploadFile | XMLHtt", Default: "-", Desc: "上传成功回调"},
		{Name: "AcceptObject:format", Type: "string", Default: "-", Desc: "接受的文件类型，与原生 input accept 属性相同，"},
		{Name: "AcceptObject:filter", Type: "`'native'` | `(file: RcFile) => boolean`", Default: "-", Desc: "文件过滤规则。设置为 `'native'` 时使用浏览器原生"},
	}
}
