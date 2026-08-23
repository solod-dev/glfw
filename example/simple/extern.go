package main

import "solod.dev/so/c"

// Parts of the OpenGL API that are used in the example program.

//so:include <OpenGL/gl.h>

//so:extern GL_COLOR_BUFFER_BIT
var GL_COLOR_BUFFER_BIT c.UInt

//so:extern glClear
func glClear(mask c.UInt)
