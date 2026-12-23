package gl

const instance = `#version 300 es
precision highp float;
layout(location=0) in vec3 aPos;
layout(location=1) in vec3 aNormal;
layout(location=2) in vec3 aOut;
layout(location=3) in vec4 iX;
layout(location=4) in vec4 iY;
layout(location=5) in vec4 iZ;
layout(location=6) in vec4 iColor;
layout(location=7) in vec4 iKind;
uniform mat4 uView;
uniform vec3 uEye;
uniform float uTime;
vec3 place(vec3 p) {
  vec3 w = iX.xyz*p.x + iY.xyz*p.y + iZ.xyz*p.z + vec3(iX.w, iY.w, iZ.w);
  if (iKind.z > 0.) { // the wind
    float k = p.y*p.y*iKind.z;
    w.x += k*0.09*sin(uTime*1.7 + w.x*0.6 + w.z*0.35);
    w.z += k*0.05*sin(uTime*2.3 + w.z*0.8);
    vec2 d = w.xz - uEye.xz; float l = length(d);
    if (l < 0.9) w.xz += d/max(l,.05)*(0.9-l)*k*.7;
  }
  return w;
}
vec3 turn(vec3 n) { return normalize(iX.xyz*(n.x/dot(iX.xyz,iX.xyz)) + iY.xyz*(n.y/dot(iY.xyz,iY.xyz)) + iZ.xyz*(n.z/dot(iZ.xyz,iZ.xyz))); }
`

const mainVertex = instance + `
uniform mat4 uShade;
out vec3 vWorld; out vec3 vLocal; out vec3 vNormal; out vec4 vShade;
flat out vec4 vColor; flat out vec4 vKind;
void main() {
  vWorld = place(aPos); vLocal = aPos; vNormal = turn(aNormal);
  vShade = uShade*vec4(vWorld + vNormal*0.05, 1.);
  vColor = iColor; vKind = iKind;
  gl_Position = uView*vec4(vWorld, 1.);
}`

const mainFragment = `#version 300 es
precision highp float;
precision highp sampler2DShadow;
in vec3 vWorld; in vec3 vLocal; in vec3 vNormal; in vec4 vShade;
flat in vec4 vColor; flat in vec4 vKind;
uniform vec3 uEye, uSun, uSunlight, uSky, uGround, uFog;
uniform float uHaze, uTime;
uniform sampler2DShadow uShadow;
uniform int uLights;
uniform vec4 uLightAt[6];
uniform vec3 uLightColor[6];
out vec4 color;
float hash(vec2 p) { p = fract(p*vec2(123.34, 456.21)); p += dot(p, p+45.32); return fract(p.x*p.y); }
float noise(vec2 p) { vec2 i = floor(p), f = fract(p); f = f*f*(3.-2.*f);
  return mix(mix(hash(i), hash(i+vec2(1,0)), f.x), mix(hash(i+vec2(0,1)), hash(i+vec2(1,1)), f.x), f.y); }
float cloud(vec2 p) { return noise(p)*.55 + noise(p*2.1+7.)*.3 + noise(p*4.3+3.)*.15; }
vec3 tile(vec2 p) { // which triangle of a net this is in, and a number for it
  p.x += p.y*.5; vec2 i = floor(p), f = fract(p); float up = step(1., f.x+f.y);
  vec2 m = i + mix(vec2(.33), vec2(.67), up);
  return vec3(m.x-m.y*.5, m.y, hash(i+up*17.3));
}
float line(float x, float w) { float d = abs(fract(x-.5)-.5), a = fwidth(x); return 1.-smoothstep(w-a, w+a, d); }
vec3 windows(vec2 uv, vec3 base, out float lit) {
  vec2 c = floor(uv), f = fract(uv);
  float in_ = step(.22, f.x)*step(f.x, .78)*step(.22, f.y)*step(f.y, .8), r = hash(c+3.7);
  lit = in_*step(.62, r);
  vec3 w = mix(vec3(1.,.62,.22), vec3(.45,.7,1.), step(.9, r));
  return mix(mix(base, base*.45, in_), w*(.55+.6*hash(c+9.)), lit);
}
float shade() {
  vec3 s = vShade.xyz*.5+.5;
  if (s.x < 0. || s.y < 0. || s.x > 1. || s.y > 1. || s.z > 1.) return 1.;
  float t = 1./2048., k = 0.;
  s.z -= .0011;
  k += texture(uShadow, s)*2.;
  k += texture(uShadow, s+vec3(t*1.3,t*.5,0)); k += texture(uShadow, s+vec3(-t*1.3,-t*.5,0));
  k += texture(uShadow, s+vec3(-t*.5,t*1.3,0)); k += texture(uShadow, s+vec3(t*.5,-t*1.3,0));
  return k/6.;
}
void main() {
  vec3 n = normalize(vNormal), c = vColor.rgb;
  if (vKind.z == 0.) { // one shade for every side, each a little different
    n = normalize(cross(dFdx(vWorld), dFdy(vWorld)));
    if (dot(n, uEye-vWorld) < 0.) n = -n;
    vec3 q = floor(n*3.+.5); c *= .88+.24*fract(sin(dot(q, vec3(12.99, 78.23, 37.72)))*437.5);
  }
  vec3 a = abs(n);
  int kind = int(vKind.x+.5);
  vec2 uv = a.y > a.x && a.y > a.z ? vWorld.xz : a.x > a.z ? vWorld.zy : vWorld.xy;
  float shine = 0., gloss = 40., glow = vColor.a, bump = 0.;
  vec3 toEye = uEye - vWorld; float far = length(toEye); toEye /= far;
  float near = 1.-smoothstep(14., 40., far);
  if (kind == 12) { color = vec4(pow(mix(c*(1.+glow), uFog, 1.-exp(-far*uHaze*.6)), vec3(1./2.2)), 1.); return; }
  if (kind == 1) { vec3 k = tile(uv*.55), j = tile(uv*2.2+5.); float q = cloud(k.xy*.42); c *= .82 + .36*smoothstep(.3,.7,q) + .1*(k.z-.5); c *= .97+.06*j.z*near; }
  else if (kind == 2) { float q = noise(uv*4.2+n.xz*2.), w = noise(uv*9.+4.); c *= .92 + .08*step(.42, q) + .06*step(.62, w)*(.4+.6*near); }
  else if (kind == 3) { float p = uv.y*1.9; if (a.y > .6) p = uv.x*1.9; float o = a.y > .6 ? uv.y : uv.x; c *= .87+.2*hash(vec2(floor(p), 3.)); c *= .93+.12*noise(vec2(o*1.4, p*9.)); c *= 1.-.42*line(p, .035)*(.3+.7*near); }
  else if (kind == 4) { vec2 b = uv*vec2(1.05, 2.6); b.x += .5*mod(floor(b.y), 2.); c *= .88+.24*hash(floor(b)); c = mix(c, c*.62, max(line(b.x,.035), line(b.y,.07))*near*(1.-step(.7,a.y))); }
  else if (kind == 5) { c *= .75+.5*noise(uv*7.); }
  else if (kind == 6) {
    if (n.y > .5) { vec2 b = uv*.5; c *= .86+.2*hash(floor(b)); c *= 1.-.28*max(line(b.x,.018), line(b.y,.018))*near; float wet = smoothstep(.56,.64, cloud(uv*.33+5.)); c = mix(c, c*.6, wet); shine = wet*.9; gloss = 90.; }
    else { float l; c = windows(uv*vec2(.55,.45), c*.8, l); glow = max(glow, l*.9); } }
  else if (kind == 7) { if (n.y < .5) { float l; c = windows(uv*vec2(.6,.5), c, l); glow = max(glow, l*.8); } }
  else if (kind == 8) { vec3 k = tile(uv*.8), j = tile(uv*3.+5.); float q = cloud(k.xy*.75); c *= .7+.5*q+.12*(k.z-.5); c *= .97+.06*j.z*near; }
  else if (kind == 9) { float q = noise(vec2(atan(vLocal.z, vLocal.x)*5.+noise(vWorld.xy)*1.6, vWorld.y*.7+vWorld.x*.5)); c *= .7+.5*smoothstep(.3,.65,q); }
  else if (kind == 10) { shine = .8; gloss = 60.; c *= .96+.08*noise(uv*3.); }
  else if (kind == 11) { c *= .95+.1*noise(vLocal.xy*9.+vLocal.z*5.); }
  else if (kind == 13) { float q = sin((vLocal.x*.8+vLocal.y+vLocal.z*.4)*17.), w = sin((vLocal.x-vLocal.y*.6+vLocal.z)*17.); c *= .86+.2*step(0., mix(q, w, step(0., vLocal.x*vLocal.z))); }
  else if (kind == 14) { c *= .8+.38*cloud(uv*1.5); }
  else if (kind == 15) { vec2 b = uv*7.; c *= .86+.18*mod(floor(b.x)+floor(b.y), 2.)*near + .09*(1.-near); }
  else if (kind == 16) { shine = 1.6; gloss = 120.; c = mix(c, uSky, .35*pow(1.-max(0., dot(n,toEye)), 2.)); }
  float d = dot(n, uSun), s = d > -.1 ? shade() : 0.;
  float lit = smoothstep(-.06, .95, d)*s;
  vec3 light = mix(uGround, uSky, n.y*.5+.5) + uSunlight*lit;
  for (int i = 0; i < uLights; i++) {
    vec3 t = uLightAt[i].xyz - vWorld; float l = length(t), k = max(0., 1.-l/uLightAt[i].w);
    light += uLightColor[i]*k*k*(.45+.55*max(0., dot(n, t/max(l,.01))))*1.6;
  }
  vec3 o = c*light;
  o += shine*uSunlight*.5*pow(max(0., dot(n, normalize(uSun+toEye))), gloss)*s;
  if (kind != 1 && kind != 8) o += c*uSky*.55*pow(1.-max(0., dot(n, toEye)), 3.)*(.35+.65*max(0.,n.y*.5+.5));
  o = mix(o, c*1.15, clamp(glow, 0., 1.));
  o = mix(o, vec3(1.), vKind.w*.75);
  o = mix(o, uFog, 1.-exp(-max(0., far-6.)*uHaze));
  o = o/(1.+.12*max(o.r, max(o.g, o.b)));
  color = vec4(pow(o*1.1, vec3(1./2.2)), 1.);
}`

const inkVertex = instance + `
out float vFar;
void main() {
  vec3 p = place(aPos), o = aOut;
  vec3 d = dot(o, o) > .01 ? normalize(iX.xyz)*o.x + normalize(iY.xyz)*o.y + normalize(iZ.xyz)*o.z : turn(aNormal);
  float far = distance(p, uEye); vFar = far;
  p += d*iKind.y*clamp(far*.16, .75, 2.6);
  gl_Position = iKind.y > 0. ? uView*vec4(p, 1.) : vec4(2., 2., 2., 1.);
}`
const inkFragment = `#version 300 es
precision highp float;
in float vFar;
uniform vec3 uInk, uFog; uniform float uHaze;
out vec4 color;
void main() { color = vec4(pow(mix(uInk, uFog, 1.-exp(-max(0., vFar-6.)*uHaze)), vec3(1./2.2)), 1.); }`

const shadeVertex = instance + `
void main() { gl_Position = iKind.x == 12. ? vec4(2., 2., 2., 1.) : uView*vec4(place(aPos), 1.); }` // light has no shadow
const shadeFragment = `#version 300 es
precision highp float;
void main() {}`

const glowVertex = instance + `
uniform vec3 uRight, uUp;
out vec2 vAt; flat out vec4 vColor;
void main() {
  vec3 p = vec3(iX.w, iY.w, iZ.w) + (uRight*aPos.x + uUp*aPos.y)*length(iX.xyz);
  vAt = aPos.xy; vColor = iColor;
  gl_Position = uView*vec4(p, 1.);
}`
const glowFragment = `#version 300 es
precision highp float;
in vec2 vAt; flat in vec4 vColor;
out vec4 color;
void main() { float k = max(0., 1.-length(vAt)); color = vec4(pow(vColor.rgb, vec3(1./2.2))*k*k*vColor.a, 1.); }`

const skyVertex = `#version 300 es
precision highp float;
uniform vec3 uRight, uUp, uAhead; uniform vec2 uWide;
out vec3 vWay;
void main() {
  vec2 p = vec2(gl_VertexID == 1 ? 3. : -1., gl_VertexID == 2 ? 3. : -1.);
  vWay = uAhead + uRight*p.x*uWide.x + uUp*p.y*uWide.y;
  gl_Position = vec4(p, 0., 1.);
}`
const skyFragment = `#version 300 es
precision highp float;
in vec3 vWay;
uniform vec3 uZenith, uMid, uHorizon, uDisc, uSun, uSunlight;
uniform float uStars, uClouds, uDiscKind, uTime;
out vec4 color;
float hash(vec2 p) { p = fract(p*vec2(123.34, 456.21)); p += dot(p, p+45.32); return fract(p.x*p.y); }
float noise(vec2 p) { vec2 i = floor(p), f = fract(p); f = f*f*(3.-2.*f);
  return mix(mix(hash(i), hash(i+vec2(1,0)), f.x), mix(hash(i+vec2(0,1)), hash(i+vec2(1,1)), f.x), f.y); }
float cloud(vec2 p) { return noise(p)*.5 + noise(p*2.1+7.)*.27 + noise(p*4.3+3.)*.15 + noise(p*8.7)*.08; }
void main() {
  vec3 d = normalize(vWay);
  float h = max(0., d.y);
  vec3 c = mix(uHorizon, uMid, smoothstep(0., .28, h)); c = mix(c, uZenith, smoothstep(.18, .85, h));
  c += uSunlight*.35*pow(max(0., dot(d, uSun)), 24.)*(1.-uStars);
  if (uStars > 0.) {
    vec3 a = abs(d); vec2 q = a.y > a.x && a.y > a.z ? d.xz/a.y : a.x > a.z ? d.zy/a.x+9. : d.xy/a.z+21.;
    vec2 g = q*34., i = floor(g), f = fract(g)-.5; float r = hash(i);
    vec2 o = vec2(hash(i+1.3), hash(i+2.7))*.6-.3;
    float k = smoothstep(.13*r*r+.02, 0., length(f-o))*step(.72, r);
    c += k*uStars*(.7+.5*sin(uTime*2.+r*90.))*mix(vec3(1.), vec3(.7,.8,1.), hash(i+4.))*smoothstep(0.,.25,d.y);
  }
  if (uDiscKind > .5) {
    vec3 u = normalize(cross(uDisc, vec3(0,1,0))), v = cross(u, uDisc);
    vec2 p = vec2(dot(d,u), dot(d,v))*(uDiscKind > 2.5 ? 7.5 : uDiscKind > 1.5 ? 5.2 : 9.); float l = length(p);
    if (dot(d, uDisc) > 0.) {
      float e = fwidth(l)*1.2, on = 1.-smoothstep(1.-e, 1.+e, l);
      if (uDiscKind < 1.5) { c += vec3(.35,.3,.5)*exp(-l*.9); c = mix(c, vec3(.93,.9,.82)*(.82+.25*step(.45, cloud(p*2.+4.))), on); }
      else if (uDiscKind < 2.5) { c += vec3(.1,.25,.6)*exp(-max(0.,l-1.)*3.5);
        vec3 s = vec3(p, sqrt(max(0.,1.-l*l))); float land = smoothstep(.5,.54, cloud(p*1.7+s.z*.7+vec2(uTime*.01,2.))), white = smoothstep(.52,.68, cloud(p*2.6+vec2(uTime*.02,9.)));
        vec3 e2 = mix(mix(vec3(.03,.2,.62), vec3(.12,.42,.12), land), vec3(1.), white*.85);
        c = mix(c, e2*(.12+1.1*smoothstep(-.25,.7, dot(s, normalize(vec3(.75,.45,.45))))), on); }
      else { c += vec3(1.,.5,.2)*.55*exp(-l*.8); c = mix(c, vec3(1.,.86,.5)*1.3, on); }
    }
  }
  if (uClouds > 0. && d.y > .015) {
    vec2 p = d.xz/(d.y+.12)*1.1 + uTime*.012; // cut into triangles, like the rest
    vec2 g = p*3.2; g.x += g.y*.5; vec2 i = floor(g), f = fract(g); i += step(1., f.x+f.y)*.33+.33; p = vec2(i.x-i.y*.5, i.y)/3.2;
    float k = cloud(p), t = smoothstep(.47,.6,k)*smoothstep(.015,.2,d.y)*uClouds;
    vec3 w = mix(uHorizon*1.05, vec3(1.), .55-.4*uStars); w = mix(w*.82, w, smoothstep(.0,.12, cloud(p+uSun.xz*.09)*-1.+k+.05));
    c = mix(c, w, t*.9);
  }
  color = vec4(pow(c, vec3(1./2.2)) + (hash(gl_FragCoord.xy)-.5)/200., 1.);
}`
