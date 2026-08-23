// Using the glfw library to open an empty window.
//
// Usage:
//
//	./build/simple
//
// Source: https://www.glfw.org/documentation.html
package main

import (
	"solod.dev/glfw/libglfw"
	"solod.dev/so/errors"
	"solod.dev/so/fmt"
	"solod.dev/so/os"
)

var ErrInit = errors.New("can't initialize glfw")
var ErrCreateWindow = errors.New("can't create window")

func main() {
	err := showWindow()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}

func showWindow() error {
	// Initialize the library.
	if libglfw.Init() == 0 {
		return ErrInit
	}
	defer libglfw.Terminate()

	// Create a windowed mode window and its OpenGL context.
	window := libglfw.CreateWindow(640, 480, "Hello World", nil, nil)
	if window == nil {
		return ErrCreateWindow
	}

	// Make the window's context current.
	libglfw.MakeContextCurrent(window)

	// Loop until the user closes the window.
	for libglfw.WindowShouldClose(window) == 0 {
		// Render here.
		glClear(GL_COLOR_BUFFER_BIT)

		// Swap front and back buffers.
		libglfw.SwapBuffers(window)

		// Poll for and process events.
		libglfw.PollEvents()
	}
	return nil
}
