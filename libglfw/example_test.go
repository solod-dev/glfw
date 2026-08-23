package libglfw_test

import (
	"solod.dev/glfw/libglfw"
	"solod.dev/so/fmt"
)

func ExampleCreateWindow() {
	if libglfw.Init() == 0 {
		fmt.Println("Can't initialize glfw")
		return
	}
	defer libglfw.Terminate()

	window := libglfw.CreateWindow(640, 480, "Hello World", nil, nil)
	if window == nil {
		fmt.Println("Can't create window")
		return
	}
	defer libglfw.DestroyWindow(window)

	libglfw.MakeContextCurrent(window)
	for libglfw.WindowShouldClose(window) == 0 {
		libglfw.SwapBuffers(window)
		libglfw.PollEvents()
	}
}
