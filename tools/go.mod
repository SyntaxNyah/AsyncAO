// Build-time checks for AsyncAO, kept out of the client's module so its dependency list stays its own.
module github.com/SyntaxNyah/AsyncAO/tools

go 1.27.0

require golang.org/x/tools v0.54.0

require (
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
)
