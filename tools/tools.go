//go:build tools

// Hugo を直接の依存として記録し、Dependabot の更新対象にする。
package tools

import _ "github.com/gohugoio/hugo"
