//go:build tools

// Package tools records Hugo as a direct dependency so Dependabot can update it.
package tools

import _ "github.com/gohugoio/hugo"
