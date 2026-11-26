module github.com/phil-mansfield/symfind_2

go 1.27.0

require github.com/phil-mansfield/chimera v0.0.0

replace github.com/phil-mansfield/chimera => ../chimera

require (
	github.com/phil-mansfield/gravitree v0.0.0
	github.com/phil-mansfield/symtable v0.0.1 // indirect
	gonum.org/v1/gonum v0.15.1 // indirect
)

replace github.com/phil-mansfield/gravitree => ../gravitree
