//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// TestCustomShaderBlendAlpha: the shader canvas is premultipliedAlpha, so alpha
// must take the source at full weight. With SRC_ALPHA for alpha too, a
// translucent pixel over the cleared canvas holds color c*a with alpha a², and
// drawImage composites it too bright (the WebGL form of #1669).
func TestCustomShaderBlendAlpha(t *testing.T) {
	// A context that records its calls. An upper-case property is a constant
	// and reads as its own name.
	gl := js.Global().Get("Function").New(`
		const calls = [];
		return new Proxy({calls}, {get: (o, k) => {
			if (k in o) return o[k];
			if (k === k.toUpperCase()) return k;
			return (...a) => {
				if (k.startsWith("blendFunc")) calls.push(k + " " + a.join(" "));
				return false;
			};
		}});
	`).Invoke()
	f32 := func(n int) js.Value { return js.Global().Get("Float32Array").New(n) }
	r := &customShaderRenderer{
		canvas: js.Global().Get("Object").New(), gl: gl,
		mvpBuf: f32(16), tmBuf: f32(16), builtinBuf: f32(16), vertexBuf: f32(4 * 9),
	}
	r.resetProgramCache()
	shader := &gui.Shader{GLSL: "frag_color = vec4(1.0);"}
	r.programs.Set(r.shaderHashes.Hash(shader), &customShaderProgram{uBuiltin: js.Null()})

	if !r.draw(&gui.RenderCmd{W: 8, H: 8, Shader: shader}, gl, 1) {
		t.Fatal("draw failed: the case would prove nothing")
	}
	want := "blendFuncSeparate SRC_ALPHA ONE_MINUS_SRC_ALPHA ONE ONE_MINUS_SRC_ALPHA"
	calls := gl.Get("calls")
	if calls.Length() != 1 || calls.Index(0).String() != want {
		t.Errorf("blend calls = %v, want %q", calls.Call("join", "; ").String(), want)
	}
}
