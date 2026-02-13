package prompts

import (
	"embed"
	"encoding/json"
	"fmt"
	"path"
	"strings"
	"text/template"
	"time"

	"github.com/samber/lo"
	"gopkg.in/yaml.v3"
)

type TemplateSet struct {
	SystemTmpl *template.Template
}

type PromptSet struct {
	fs      embed.FS
	prompts map[string]*template.Template
}

func MustNewPromptSet(fs embed.FS, root string) *PromptSet {
	return lo.Must(NewPromptSet(fs, root))
}

var funcs = template.FuncMap{
	"json": marshalJSON,
	"yaml": marshalYAML,
	"error": func(err error) string {
		return err.Error()
	},
	"now": func() string {
		return time.Now().Format("2006-01-02 15:04:05")
	},
	// a date string without time, suitable for prompt caching
	"date": func() string {
		return time.Now().Format("2006-01-02")
	},
	"timestamp": func() string {
		return fmt.Sprintf("%d", time.Now().Unix())
	},
	// add a comment to the prompt, it renders nothing
	"comment": func(text string) string {
		return ""
	},
	// ensure correct indentation in structured lists, e.g. `- {{ .indent .Description "  " }}`
	"indent": indent,
	// truncate a string to a maximum length, adding "..." if truncated
	"truncate": truncate,
}

func marshalJSON(v any) string {
	data, _ := json.Marshal(v)
	return string(data)
}

func marshalYAML(v any) string {
	data, _ := yaml.Marshal(v)
	return string(data)
}

func indent(text string, indent string) string {
	return strings.ReplaceAll(text, "\n", "\n"+indent)
}

func truncate(maxLen int, text interface{}) string {
	var str string
	switch v := text.(type) {
	case string:
		str = v
	case fmt.Stringer:
		str = v.String()
	default:
		str = fmt.Sprintf("%v", v)
	}

	if len(str) <= maxLen {
		return str
	}
	return str[:maxLen] + "..."
}

func NewPromptSet(fs embed.FS, root string) (*PromptSet, error) {
	// 1) 收集所有模板文件内容到内存，构建 key -> content
	files := make(map[string]string)
	var collect func(string) error
	collect = func(dir string) error {
		entries, err := fs.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			name := entry.Name()
			fullPath := path.Join(dir, name)
			if entry.IsDir() {
				if err := collect(fullPath); err != nil {
					return err
				}
				continue
			}
			if !strings.HasSuffix(name, ".go.tmpl") {
				continue
			}
			b, err := fs.ReadFile(fullPath)
			if err != nil {
				return err
			}
			relPath := fullPath
			if strings.HasPrefix(fullPath, root+"/") {
				relPath = strings.TrimPrefix(fullPath, root+"/")
			}
			key := strings.TrimSuffix(relPath, ".go.tmpl")
			files[key] = string(b)
		}
		return nil
	}
	if err := collect(root); err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no templates in template set")
	}
	// 2) 构建一个根模板，注册统一的 Funcs
	rootTmpl := template.New("__root__").Funcs(funcs)
	// 3) 将所有文件解析到同一命名空间，支持模板间的嵌套/引用（例如主模板 `{{ template "partials/header" . }}` 调用子模板）
	// 为确保嵌套引用模板名为 key，在 parse 时用 New(key) 绑定，再 Parse 文件内容
	prompts := make(map[string]*template.Template, len(files))
	for key, content := range files {
		// 每个文件成为一个命名模板，模板名即 key
		// 允许文件内部再定义 `{{ define "partials/header" }}...{{ end }}` 等子定义
		// 若文件本身未使用 define，则该 New(key).Parse(content) 的主体名就是 key
		entryTemplate, err := rootTmpl.New(key).Parse(content)
		if err != nil {
			return nil, fmt.Errorf("parse template %q: %w", key, err)
		}
		prompts[key] = entryTemplate
	}
	return &PromptSet{fs: fs, prompts: prompts}, nil
}

func (p *PromptSet) GetTemplate(name string) *template.Template {
	return p.prompts[name]
}

func WithSystemMessage(tpl *template.Template, vars map[string]any) (string, error) {
	var buf strings.Builder
	err := tpl.Execute(&buf, vars)
	if err != nil {
		return "", err
	}
	return buf.String(), nil
}
