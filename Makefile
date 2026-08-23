.PHONY: bind example help
.DEFAULT_GOAL := help

PKG_CONFIG := PKG_CONFIG_PATH=/opt/homebrew/opt/glfw/lib/pkgconfig:$(PKG_CONFIG_PATH) pkg-config
INC_DIR := $(shell $(PKG_CONFIG) --variable=includedir glfw3 2>/dev/null)

ifeq ($(INC_DIR),)
  INC_DIR := /opt/homebrew/include
  GLFW_FLAGS  := -I/opt/homebrew/include -L/opt/homebrew/lib
else
  GLFW_FLAGS  := $(shell $(PKG_CONFIG) --cflags-only-I --libs-only-L glfw3)
endif

# glfw draws through OpenGL, so an example that renders needs the GL headers
# and library. macOS keeps them in a framework and marks the API deprecated.
ifeq ($(shell uname -s),Darwin)
  GL_CFLAGS  := -DGL_SILENCE_DEPRECATION
  GL_LDFLAGS := -framework OpenGL
else
  GL_LDFLAGS := -lGL
endif

CFLAGS ?= $(GLFW_FLAGS) $(GL_CFLAGS)
LDFLAGS ?= $(GL_LDFLAGS)

help:
	@echo "Usage: make [target]"
	@echo "Targets:"
	@echo "  bind                - Generate the bindings"
	@echo "  example name=<name> - Build an example program"

bind:
	@sobind -o libglfw/extern.go -pkg=libglfw -D GLFW_INCLUDE_NONE -I $(INC_DIR) -style=cap -strip=glfw_ -strip=glfw $(INC_DIR)/GLFW/glfw3.h

example:
	@CFLAGS="$(CFLAGS)" LDFLAGS="$(LDFLAGS)" so build -check=sanitize -o ./build/$(name) ./example/$(name)
