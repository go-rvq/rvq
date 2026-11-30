// The colors of the preview by WebGL, when there is one: the same controls as
// applyColors (the gains of the white balance, the temperature and the tint;
// the table of the tones, toneLUT; the saturation or the grays; the invert;
// the sharpness), a pass on the GPU — the preview follows a control dragged
// with no wait. The image saved is made by applyColors (the CPU, at full
// resolution): this is for what is seen. No WebGL (or lost, or the image
// larger than it takes): null, and applyColors draws it.

import {gains, isNeutral, toneLUT, type Colors} from './colors'

const VERT = `
attribute vec2 a_pos;
varying vec2 v_uv;
void main() {
  v_uv = a_pos * 0.5 + 0.5;
  gl_Position = vec4(a_pos, 0.0, 1.0);
}`

// the colors: as applyColors, a pixel 0..255 each step
const FRAG_COLORS = `
precision mediump float;
varying vec2 v_uv;
uniform sampler2D u_src;
uniform sampler2D u_lut;
uniform vec3 u_gain;
uniform float u_sat;
uniform float u_gray;
uniform float u_invert;
float tone(float v) {
  float i = floor(clamp(v, 0.0, 255.0) + 0.5);
  return texture2D(u_lut, vec2((i + 0.5) / 256.0, 0.5)).r * 255.0;
}
void main() {
  vec4 p = texture2D(u_src, v_uv);
  vec3 c = clamp(floor(p.rgb * 255.0 + 0.5) * u_gain, 0.0, 255.0);
  c = vec3(tone(c.r), tone(c.g), tone(c.b));
  float l = dot(c, vec3(0.299, 0.587, 0.114));
  float s = u_gray > 0.5 ? 0.0 : u_sat;
  c = clamp(l + (c - l) * s, 0.0, 255.0);
  if (u_invert > 0.5) c = 255.0 - c;
  gl_FragColor = vec4(c / 255.0, p.a);
}`

// the sharpness: as sharpen, the 3×3 box (the border pixels as they are)
const FRAG_SHARPEN = `
precision mediump float;
varying vec2 v_uv;
uniform sampler2D u_src;
uniform vec2 u_px;
uniform float u_k;
void main() {
  vec4 p = texture2D(u_src, v_uv);
  vec2 xy = v_uv / u_px;
  if (xy.x < 1.0 || xy.y < 1.0 || xy.x > 1.0 / u_px.x - 1.0 || xy.y > 1.0 / u_px.y - 1.0) {
    gl_FragColor = p;
    return;
  }
  vec3 sum = vec3(0.0);
  for (int dy = -1; dy <= 1; dy++) {
    for (int dx = -1; dx <= 1; dx++) {
      sum += texture2D(u_src, v_uv + vec2(float(dx), float(dy)) * u_px).rgb;
    }
  }
  vec3 blur = sum / 9.0;
  gl_FragColor = vec4(clamp(p.rgb + (p.rgb - blur) * u_k, 0.0, 1.0), p.a);
}`

interface GL {
  gl: WebGLRenderingContext
  canvas: HTMLCanvasElement
  colors: WebGLProgram
  sharpen: WebGLProgram
  quad: WebGLBuffer
  max: number
}

let state: GL | null | undefined

// glState: the context, made once (null: none, or lost).
function glState(): GL | null {
  if (state !== undefined) return state
  state = null
  try {
    if (typeof document === 'undefined') return null
    const canvas = document.createElement('canvas')
    const gl = canvas.getContext('webgl', {premultipliedAlpha: false, preserveDrawingBuffer: true}) as WebGLRenderingContext | null
    if (!gl) return null
    const colors = program(gl, VERT, FRAG_COLORS)
    const sharpen = program(gl, VERT, FRAG_SHARPEN)
    const quad = gl.createBuffer()
    if (!colors || !sharpen || !quad) return null
    gl.bindBuffer(gl.ARRAY_BUFFER, quad)
    gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 1, -1, -1, 1, 1, 1]), gl.STATIC_DRAW)
    canvas.addEventListener('webglcontextlost', () => (state = null))
    state = {gl, canvas, colors, sharpen, quad, max: gl.getParameter(gl.MAX_TEXTURE_SIZE)}
  } catch {
    state = null
  }
  return state
}

function program(gl: WebGLRenderingContext, vs: string, fs: string): WebGLProgram | null {
  const p = gl.createProgram()
  if (!p) return null
  for (const [type, src] of [[gl.VERTEX_SHADER, vs], [gl.FRAGMENT_SHADER, fs]] as const) {
    const sh = gl.createShader(type)
    if (!sh) return null
    gl.shaderSource(sh, src)
    gl.compileShader(sh)
    if (!gl.getShaderParameter(sh, gl.COMPILE_STATUS)) return null
    gl.attachShader(p, sh)
  }
  gl.linkProgram(p)
  return gl.getProgramParameter(p, gl.LINK_STATUS) ? p : null
}

function texture(gl: WebGLRenderingContext): WebGLTexture {
  const t = gl.createTexture()!
  gl.bindTexture(gl.TEXTURE_2D, t)
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
  return t
}

function draw(gl: WebGLRenderingContext, p: WebGLProgram, quad: WebGLBuffer) {
  gl.useProgram(p)
  gl.bindBuffer(gl.ARRAY_BUFFER, quad)
  const a = gl.getAttribLocation(p, 'a_pos')
  gl.enableVertexAttribArray(a)
  gl.vertexAttribPointer(a, 2, gl.FLOAT, false, 0, 0)
  gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4)
}

// glColored: the colors of c on src by WebGL, a new canvas; null when there
// is no WebGL (or src is too large for it): applyColors, then.
export function glColored(src: HTMLCanvasElement, c: Colors): HTMLCanvasElement | null {
  if (isNeutral(c)) return src
  const st = glState()
  if (!st || src.width < 1 || src.height < 1 || src.width > st.max || src.height > st.max) return null
  const {gl, canvas, quad} = st
  const w = src.width,
    h = src.height
  const made: WebGLTexture[] = []
  let fb: WebGLFramebuffer | null = null
  try {
    canvas.width = w
    canvas.height = h
    gl.viewport(0, 0, w, h)
    gl.pixelStorei(gl.UNPACK_PREMULTIPLY_ALPHA_WEBGL, false)
    // the rows: the canvas' top is the texture's last row
    gl.pixelStorei(gl.UNPACK_FLIP_Y_WEBGL, true)

    const srcTex = texture(gl)
    made.push(srcTex)
    gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, src)

    gl.pixelStorei(gl.UNPACK_FLIP_Y_WEBGL, false)
    const lutTex = texture(gl)
    made.push(lutTex)
    gl.texImage2D(gl.TEXTURE_2D, 0, gl.LUMINANCE, 256, 1, 0, gl.LUMINANCE, gl.UNSIGNED_BYTE, new Uint8Array(toneLUT(c)))

    const sharp = c.sharpness > 0
    if (sharp) {
      // the colors into a texture, the sharpness from it
      const mid = texture(gl)
      made.push(mid)
      gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, w, h, 0, gl.RGBA, gl.UNSIGNED_BYTE, null)
      fb = gl.createFramebuffer()
      gl.bindFramebuffer(gl.FRAMEBUFFER, fb)
      gl.framebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.TEXTURE_2D, mid, 0)
      if (gl.checkFramebufferStatus(gl.FRAMEBUFFER) !== gl.FRAMEBUFFER_COMPLETE) return null
    }

    const p = st.colors
    gl.useProgram(p)
    gl.activeTexture(gl.TEXTURE0)
    gl.bindTexture(gl.TEXTURE_2D, srcTex)
    gl.uniform1i(gl.getUniformLocation(p, 'u_src'), 0)
    gl.activeTexture(gl.TEXTURE1)
    gl.bindTexture(gl.TEXTURE_2D, lutTex)
    gl.uniform1i(gl.getUniformLocation(p, 'u_lut'), 1)
    gl.uniform3fv(gl.getUniformLocation(p, 'u_gain'), gains(c))
    gl.uniform1f(gl.getUniformLocation(p, 'u_sat'), 1 + c.saturation / 100)
    gl.uniform1f(gl.getUniformLocation(p, 'u_gray'), c.grayscale ? 1 : 0)
    gl.uniform1f(gl.getUniformLocation(p, 'u_invert'), c.invert ? 1 : 0)
    draw(gl, p, quad)

    if (sharp) {
      gl.bindFramebuffer(gl.FRAMEBUFFER, null)
      const q = st.sharpen
      gl.useProgram(q)
      gl.activeTexture(gl.TEXTURE0)
      gl.bindTexture(gl.TEXTURE_2D, made[2])
      gl.uniform1i(gl.getUniformLocation(q, 'u_src'), 0)
      gl.uniform2f(gl.getUniformLocation(q, 'u_px'), 1 / w, 1 / h)
      gl.uniform1f(gl.getUniformLocation(q, 'u_k'), (c.sharpness / 100) * 1.5)
      draw(gl, q, quad)
    }
    if (gl.getError() !== gl.NO_ERROR || gl.isContextLost()) return null

    // a canvas of its own (the preview keeps it; the context draws the next)
    const out = document.createElement('canvas')
    out.width = w
    out.height = h
    out.getContext('2d')!.drawImage(canvas, 0, 0)
    return out
  } catch {
    return null
  } finally {
    if (fb) gl.deleteFramebuffer(fb)
    for (const t of made) gl.deleteTexture(t)
  }
}
