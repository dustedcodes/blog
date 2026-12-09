module github.com/dustedcodes/blog

go 1.27.4

require (
	github.com/alecthomas/chroma/v2 v2.20.0
	github.com/dustedcodes/go-pkg v0.0.0
	github.com/yuin/goldmark v1.7.13
	github.com/yuin/goldmark-highlighting/v2 v2.0.0-20230729083705-37449abec8cc
)

replace github.com/dustedcodes/go-pkg => ../go-pkg

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/dlclark/regexp2 v1.11.5 // indirect
	github.com/tdewolff/minify/v2 v2.25.0 // indirect
	github.com/tdewolff/parse/v2 v2.25.0 // indirect
	go.opentelemetry.io/otel v1.48.0 // indirect
	go.opentelemetry.io/otel/trace v1.48.0 // indirect
)
