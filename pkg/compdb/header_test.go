package compdb

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEntry_ForHeader(t *testing.T) {
	const header = "/p/inc/a.h"

	tests := []struct {
		name string
		file string // default "../src/a.cpp"
		args []string
		want []string
	}{
		{
			name: "output and dependency files are dropped",
			args: []string{
				"c++", "-I../inc", "-std=c++17", "-MD", "-MT", "a.o", "-MF", "a.d", "-Wp,-MMD,.a.d", "-MP",
				"-o", "a.o", "-ob.o", "-c", "../src/a.cpp",
			},
			want: []string{"c++", "-I../inc", "-std=c++17", "-c", "-x", "c++-header", header},
		},
		{
			name: "c",
			file: "a.c", args: []string{"cc", "-std=c99", "-c", "/p/src/a.c"},
			want: []string{"cc", "-std=c99", "-c", "-x", "c-header", header},
		},
		{
			name: "c file, c++ driver behind a launcher",
			file: "a.c", args: []string{"ccache", "/usr/bin/clang++-18", "a.c"},
			want: []string{"ccache", "/usr/bin/clang++-18", "-x", "c++-header", header},
		},
		{
			name: "a c++ standard is not a c++ driver",
			file: "a.c", args: []string{"cc", "-std=c++17", "a.c"},
			want: []string{"cc", "-std=c++17", "-x", "c-header", header},
		},
		{
			name: "upper-case .C is c++",
			file: "a.C", args: []string{"cc", "a.C"},
			want: []string{"cc", "-x", "c++-header", header},
		},
		{
			name: "-x wins over the extension",
			file: "a.c", args: []string{"cc", "-x", "c++", "a.c"},
			want: []string{"cc", "-x", "c++-header", header},
		},
		{
			name: "joined -x, icc -xHost",
			args: []string{"icc", "-xc", "-xHost", "../src/a.cpp"},
			want: []string{"icc", "-xHost", "-x", "c-header", header},
		},
		{
			name: "objective-c++",
			file: "a.mm", args: []string{"clang", "-c", "a.mm"},
			want: []string{"clang", "-c", "-x", "objective-c++-header", header},
		},
		{
			name: "assembler",
			file: "a.S", args: []string{"cc", "-x", "assembler-with-cpp", "a.S"},
			want: []string{"cc", "-x", "c-header", header},
		},
		{
			name: "cmake precompiled header",
			file: "cmake_pch.hxx.cxx",
			args: []string{
				"c++", "-Xclang", "-emit-pch", "-Xclang", "-include", "-Xclang", "/p/cmake_pch.hxx",
				"-x", "c++-header", "-o", "cmake_pch.hxx.pch", "-c", "/p/cmake_pch.hxx.cxx",
			},
			want: []string{"c++", "-Xclang", "-include", "-Xclang", "/p/cmake_pch.hxx", "-c", "-x", "c++-header", header},
		},
		{
			name: "double dash stays before the file",
			args: []string{"clang++", "-c", "--", "../src/a.cpp"},
			want: []string{"clang++", "-c", "-x", "c++-header", "--", header},
		},
		{
			name: "cl",
			file: `C:\p\src\a.cpp`,
			args: []string{
				`C:\VC\cl.exe`, "/nologo", "/MD", "/std:c++17", `/IC:\p\inc`, "/FIforced.h", "/Yustdafx.h", "/Fpa.pch",
				"/Foa.obj", "/Fda.pdb", "/FS", "/c", `C:\p\src\a.cpp`,
			},
			want: []string{
				`C:\VC\cl.exe`, "/nologo", "/MD", "/std:c++17", `/IC:\p\inc`, "/FIforced.h",
				"/FS", "/c", "/TP", header,
			},
		},
		{
			name: "cl, c by extension",
			file: "A.C", args: []string{"cl", "-MT", "-c", "A.C"},
			want: []string{"cl", "-MT", "-c", "/TC", header},
		},
		{
			name: "cl, language flags",
			file: "a.c", args: []string{"clang-cl", "/TP", "-o", "a.obj", "--", "a.c"},
			want: []string{"clang-cl", "/TP", "--", header},
		},
		{
			name: "cl, language flag with the file",
			args: []string{"cl", "/c", "/Tc../src/a.cpp"},
			want: []string{"cl", "/c", "/TC", header},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.file == "" {
				tt.file = "../src/a.cpp"
			}

			e := Entry{Directory: "/p/build", File: tt.file, Arguments: tt.args, Output: "a.o"}
			before := append([]string(nil), tt.args...)

			assert.Equal(t, Entry{Directory: "/p/build", File: header, Arguments: tt.want}, e.ForHeader(header))
			assert.Equal(t, before, e.Arguments)
		})
	}
}
