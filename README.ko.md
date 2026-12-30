<div align="center">

<img src="examples/paper-cup.svg" width="116" height="116" alt="CUPBOKKI">

[English](README.md) &nbsp; · &nbsp; **한국어** &nbsp; · &nbsp; [日本語](README.ja.md) &nbsp; · &nbsp; [简体中文](README.zh-CN.md)

# CUPBOKKI

웹 앱에서 계산을 맡는 부분만 따로 작성해 WebAssembly로 옮기려고 만든 컴파일러입니다.<br>실행 파일 하나가 **bokki script** 또는 **WAT**를 `.wasm`으로 변환합니다.

[실행 파일 다운로드](#실행-파일-다운로드) · [예제 22개 · 장면 31개](https://multteog.github.io/cupbokki/?lang=ko) · [벤치마크](#예제로-측정한-성능) · [언어 명세](docs/language.md) · [명령줄과 Go API](docs/command-line.md)

</div>

## 실행 파일 다운로드

표준 모듈은 실행 파일에 포함되어 있습니다. Wasm을 만드는 데 Go, C 컴파일러, Node.js는 필요하지 않습니다.

| 운영체제 | 실행 파일 |
| --- | --- |
| Windows x64 | [cupbokki.exe](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.2/cupbokki.exe) |
| Linux x64 | [cupbokki](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.2/cupbokki) |

macOS용 다운로드와 체크섬은 각 아키텍처의 실기 검증이 끝나면 이 표에 추가됩니다.

[v0.1.0-rc.2](https://github.com/multteog/cupbokki/releases/tag/v0.1.0-rc.2) · [SHA-256](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.2/SHA256SUMS)

## 첫 Wasm 모듈

실행 파일과 같은 폴더에 아래 코드를 `speed.bokki`로 저장합니다. 이 함수는 가로와 세로 방향의 속도에서 속력을 구합니다.

```bokki
export f32 speed(f32 vx, f32 vy) {
    return f32.sqrt(vx * vx + vy * vy);
}
```

그 폴더에서 운영체제에 맞는 명령을 실행하면 `speed.wasm`이 생성됩니다. 이 예제의 결과는 **64바이트**이며 외부에서 가져오는 함수나 값이 없습니다.

**Windows · PowerShell**

```powershell
.\cupbokki.exe speed.bokki
```

**Linux**

```sh
chmod +x cupbokki
./cupbokki speed.bokki
```

<details>
<summary>Node.js에서 결과 확인하기</summary>

다음 코드를 같은 폴더에 `speed.mjs`로 저장하고 `node speed.mjs`를 실행하면 `5`가 출력됩니다.

```js
import { readFileSync } from 'node:fs';
const bytes = readFileSync('speed.wasm');
const instance = new WebAssembly.Instance(new WebAssembly.Module(bytes));
console.log(instance.exports.speed(3, 4));
```

</details>

## 예제 22개 · 장면 31개

| 2D 유체 · 입자 16,000개 | 3D 천 · 입자 16,384개 |
| :---: | :---: |
| [![2D 유체 · 입자 16,000개](docs/screenshots/fluid-2d.png)](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=ko) | [![3D 천 · 입자 16,384개](docs/screenshots/cloth-3d.png)](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=ko) |

왼쪽의 유체를 계산하는 Wasm 모듈은 **6,568바이트**, 오른쪽의 천을 계산하는 모듈은 **8,766바이트**입니다. 각 모듈은 계산 결과를 선형 메모리에 쓰고, WebGL2 렌더러는 형식화 배열로 그 값을 읽습니다. 용량은 시뮬레이션 모듈만 측정했습니다.

**[웹 예제 모음 열기](https://multteog.github.io/cupbokki/?lang=ko)** · 미리보기나 제목을 누르면 WebGL2를 지원하는 브라우저에서 바로 실행됩니다. 설치할 필요가 없습니다.

갤러리나 실행 화면 상단에서 모드를 선택합니다. [갤러리 배수](examples/results.json)는 50회 예열 후 200회 측정한 JS 시간 중앙값을 Wasm 시간 중앙값으로 나눈 값입니다. 표에는 입력 크기별 범위를 표시하며 그리기는 제외합니다.

| 미리보기 | 실행 | 관찰할 내용 | JS ÷ Wasm | 소스 |
| :---: | --- | --- | ---: | :---: |
| <a href="https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=ko"><img src="docs/screenshots/mesh-voxels.png" width="144" alt="동적 메시 복셀화"></a> | [▶ 동적 메시 복셀화](https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=ko) | 메시를 움직이며 128³ 격자의 복셀 단면 확인 | 1.52–2.10× | [bokki](examples/example-mesh-voxels/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raytracing/index.html?lang=ko"><img src="docs/screenshots/raytracing.png" width="69" alt="레이 트레이싱"></a> <a href="https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=ko"><img src="docs/screenshots/pathtracing.png" width="69" alt="패스 트레이싱"></a> | **광선·경로 추적**<br>[▶ 레이 트레이싱](https://multteog.github.io/cupbokki/example-raytracing/index.html?lang=ko)<br>[▶ 패스 트레이싱](https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=ko) | 거울 구의 반사와 부드러운 그림자<br>간접광의 색 번짐과 노이즈 감소 | 4.12–4.15×<br>2.24–2.27× | [Ray tracing](examples/example-raytracing/scene.bokki)<br>[Path tracing](examples/example-pathtracing/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=ko"><img src="docs/screenshots/fluid-2d.png" width="144" alt="2D 유체"></a> | [▶ 2D 유체](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=ko) | 입자 16,000개가 만드는 파도 | 7.25–7.53× | [bokki](examples/example-fluid-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=ko"><img src="docs/screenshots/cloth-3d.png" width="144" alt="3D 천"></a> | [▶ 3D 천](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=ko) | 바람과 장력, 구체와의 충돌 | 5.09–5.38× | [bokki](examples/example-cloth-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=ko"><img src="docs/screenshots/physics-2d.png" width="69" alt="2D 물리"></a> <a href="https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=ko"><img src="docs/screenshots/physics-3d.png" width="69" alt="3D 물리"></a> | **강체 물리**<br>[▶ 2D 물리](https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=ko)<br>[▶ 3D 물리](https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=ko) | 강체 10,000개의 충돌<br>구와 상자 4,000개가 부딪히며 쌓이는 모습 | 2.75–2.88×<br>2.92–3.36× | [2D](examples/example-physics-2d/scene.bokki)<br>[3D](examples/example-physics-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=ko"><img src="docs/screenshots/crowd-2d.png" width="69" alt="2D 군중"></a> <a href="https://multteog.github.io/cupbokki/example-crowd-3d/index.html?lang=ko"><img src="docs/screenshots/crowd-3d.png" width="69" alt="3D 군집"></a> | **군집 이동**<br>[▶ 2D 군중](https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=ko)<br>[▶ 3D 군집](https://multteog.github.io/cupbokki/example-crowd-3d/index.html?lang=ko) | 교차로에서 서로를 피하는 20,000명<br>장애물과 포식자를 피하는 무리 | 2.00–2.41×<br>4.17–4.93× | [2D](examples/example-crowd-2d/scene.bokki)<br>[3D](examples/example-crowd-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-pathfinding-2d/index.html?lang=ko&amp;variant=mesh"><img src="docs/screenshots/pathfinding-2d.png" width="69" alt="2D 길 찾기"></a> <a href="https://multteog.github.io/cupbokki/example-pathfinding-3d/index.html?lang=ko"><img src="docs/screenshots/pathfinding-3d.png" width="69" alt="3D 길 찾기"></a> | **경로 탐색**<br>[▶ 2D 길 찾기](https://multteog.github.io/cupbokki/example-pathfinding-2d/index.html?lang=ko&variant=mesh)<br>[▶ 3D 길 찾기](https://multteog.github.io/cupbokki/example-pathfinding-3d/index.html?lang=ko) | 벽을 그려 내비게이션 메시 위의 경로 변경<br>높낮이가 있는 지형 위의 이동 경로 | 1.15–1.17×<br>1.15–1.20× | [2D](examples/example-pathfinding-2d/scene.bokki)<br>[3D](examples/example-pathfinding-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=ko"><img src="docs/screenshots/raycasting-2d.png" width="69" alt="2D 빛과 그림자"></a> <a href="https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=ko"><img src="docs/screenshots/raycasting-3d.png" width="69" alt="3D 광선 추적"></a> | **레이 캐스팅**<br>[▶ 2D 빛과 그림자](https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=ko)<br>[▶ 3D 광선 추적](https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=ko) | 광선 65,536개로 계산한 그림자 경계<br>CPU로 그리는 움직이는 물체와 그림자 | 2.60–2.65×<br>2.11–3.20× | [2D](examples/example-raycasting-2d/scene.bokki)<br>[3D](examples/example-raycasting-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=ko"><img src="docs/screenshots/terrain-3d.png" width="144" alt="3D 지형"></a> | [▶ 3D 지형](https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=ko) | 프랙털 노이즈로 만든 부드러운 지형 | 2.49–2.58× | [bokki](examples/example-terrain-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-template/index.html?lang=ko"><img src="docs/screenshots/template.png" width="69" alt="2D 중력"></a> <a href="https://multteog.github.io/cupbokki/example-template-3d/index.html?lang=ko"><img src="docs/screenshots/template-3d.png" width="69" alt="3D 입체 도형"></a> | **기본 장면**<br>[▶ 2D 중력](https://multteog.github.io/cupbokki/example-template/index.html?lang=ko)<br>[▶ 3D 입체 도형](https://multteog.github.io/cupbokki/example-template-3d/index.html?lang=ko) | 입자 2,000개의 중력 상호작용을 담은 시작 예제<br>입체 도형이 튀어 오르는 시작 예제 | 6.04–6.12×<br>2.01–3.51× | [2D](examples/example-template/scene.bokki)<br>[3D](examples/example-template-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-image/index.html?lang=ko"><img src="docs/screenshots/image.png" width="144" alt="이미지 필터"></a> | [▶ 이미지 필터](https://multteog.github.io/cupbokki/example-image/index.html?lang=ko) | 사진을 놓고 드래그해 3×3 필터 전후 비교 | 2.11–2.48× | [bokki](examples/example-image/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fractal/index.html?lang=ko"><img src="docs/screenshots/fractal.png" width="144" alt="만델브로와 줄리아"></a> | [▶ 만델브로와 줄리아](https://multteog.github.io/cupbokki/example-fractal/index.html?lang=ko) | 드래그와 확대·축소로 탈출 시간 프랙탈 탐색 | 1.03–1.13× | [bokki](examples/example-fractal/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-reaction/index.html?lang=ko"><img src="docs/screenshots/reaction.png" width="144" alt="반응 확산"></a> | [▶ 반응 확산](https://multteog.github.io/cupbokki/example-reaction/index.html?lang=ko) | 물질을 그려 넣고 공급률과 감소율 조절 | 1.27–1.32× | [bokki](examples/example-reaction/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=ko"><img src="docs/screenshots/rasterizer.png" width="144" alt="소프트웨어 래스터라이저"></a> | [▶ 소프트웨어 래스터라이저](https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=ko) | 드래그로 CPU 그림자 맵과 텍스처를 적용한 메시 회전 | 1.01–1.16× | [bokki](examples/example-rasterizer/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-neural/index.html?lang=ko"><img src="docs/screenshots/neural.png" width="144" alt="신경망 분류기"></a> | [▶ 신경망 분류기](https://multteog.github.io/cupbokki/example-neural/index.html?lang=ko) | 점에 분류를 지정하고 신경망의 결정 경계 관찰 | 1.19–1.82× | [bokki](examples/example-neural/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fft/index.html?lang=ko"><img src="docs/screenshots/fft.png" width="144" alt="오디오 스펙트럼 · FFT"></a> | [▶ 오디오 스펙트럼 · FFT](https://multteog.github.io/cupbokki/example-fft/index.html?lang=ko) | 신호 주파수를 바꾸며 기수 2 FFT 피크 관찰 | 1.30–1.61× | [bokki](examples/example-fft/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-compression/index.html?lang=ko"><img src="docs/screenshots/compression.png" width="144" alt="바이트 압축"></a> | [▶ 바이트 압축](https://multteog.github.io/cupbokki/example-compression/index.html?lang=ko) | 입력 패턴별 연속 길이와 LZ 참조 압축 비교 | 1.04–1.07× | [bokki](examples/example-compression/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-sorting/index.html?lang=ko"><img src="docs/screenshots/sorting.png" width="144" alt="정수 정렬"></a> | [▶ 정수 정렬](https://multteog.github.io/cupbokki/example-sorting/index.html?lang=ko) | 입력 분포를 바꾸며 기수 정렬과 병합 정렬 비교 | 1.51–1.71× | [bokki](examples/example-sorting/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-voxels/index.html?lang=ko"><img src="docs/screenshots/voxels.png" width="144" alt="복셀 지형"></a> | [▶ 복셀 지형](https://multteog.github.io/cupbokki/example-voxels/index.html?lang=ko) | 지형의 높이를 바꾸며 노출된 복셀 면 추출 | 1.20–1.24× | [bokki](examples/example-voxels/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-culling/index.html?lang=ko"><img src="docs/screenshots/culling.png" width="144" alt="도시 컬링"></a> | [▶ 도시 컬링](https://multteog.github.io/cupbokki/example-culling/index.html?lang=ko) | 시야각을 바꾸며 미니맵에서 건물의 가시성 확인 | 1.10–4.23× | [bokki](examples/example-culling/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-vxgi/index.html?lang=ko"><img src="docs/screenshots/vxgi.png" width="69" alt="VXGI · 복셀 콘 추적"></a> <a href="https://multteog.github.io/cupbokki/example-svogi/index.html?lang=ko"><img src="docs/screenshots/svogi.png" width="69" alt="SVOGI · 희소 옥트리"></a> <a href="https://multteog.github.io/cupbokki/example-sdfgi/index.html?lang=ko"><img src="docs/screenshots/sdfgi.png" width="69" alt="SDFGI · 거리장"></a> <a href="https://multteog.github.io/cupbokki/example-probe-gi/index.html?lang=ko"><img src="docs/screenshots/probe-gi.png" width="69" alt="복셀 조명 프로브"></a> | **복셀 전역 조명**<br>[▶ VXGI · 복셀 콘 추적](https://multteog.github.io/cupbokki/example-vxgi/index.html?lang=ko)<br>[▶ SVOGI · 희소 옥트리](https://multteog.github.io/cupbokki/example-svogi/index.html?lang=ko)<br>[▶ SDFGI · 거리장](https://multteog.github.io/cupbokki/example-sdfgi/index.html?lang=ko)<br>[▶ 복셀 조명 프로브](https://multteog.github.io/cupbokki/example-probe-gi/index.html?lang=ko) | 두 겹의 복셀 볼륨에서 반사광 추적<br>빈 공간을 건너뛰며 복셀 표면 탐색<br>표면까지의 거리로 광선 이동 폭 조절<br>격자점에 저장된 방향별 조명 보간 | 1.21–1.40×<br>1.91–1.95×<br>1.84–2.42×<br>1.48–1.82× | [VXGI](examples/example-vxgi/scene.bokki)<br>[SVOGI](examples/example-svogi/scene.bokki)<br>[SDFGI](examples/example-sdfgi/scene.bokki)<br>[Probes](examples/example-probe-gi/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-smoke/index.html?lang=ko"><img src="docs/screenshots/smoke.png" width="144" alt="3D 유체 · 연기"></a> | [▶ 3D 유체 · 연기](https://multteog.github.io/cupbokki/example-smoke/index.html?lang=ko) | 압력 보정을 적용한 3D 속도장에서 연기 발생기 이동 | 1.29–1.36× | [bokki](examples/example-smoke/scene.bokki) |

## 예제로 측정한 성능

### [▶ 동적 메시 복셀화](https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=ko)

회전하는 메시를 드래그하고 삼각형 수와 깊이 단면을 바꿔 보세요. **세 방식 비교**를 누르면 워커에서 같은 회전 경로를 측정합니다. 매 프레임 128³ 격자를 비우고 삼각형을 변환한 뒤 교차하는 셀을 표시합니다. SIMD로 삼각형 네 개의 좌표를 변환하고 격자 범위를 함께 계산합니다. 교차 검사가 필요한 셀에서는 각 변을 YZ·ZX·XY 평면에 투영해 동시에 검사합니다. 여러 삼각형이 같은 워드에 기록할 수 있어 비트 쓰기는 하나씩 처리합니다.

| 삼각형 수 | JS | Wasm | Wasm SIMD |
| ---: | ---: | ---: | ---: |
| 32,768 | 4.899 / 0.24 | 3.085 / 0.38 | 2.532 / 0.47 |
| 65,536 | 5.409 / 0.44 | 3.106 / 0.76 | 2.262 / 1.04 |
| 131,072 | 7.922 / 0.60 | 4.253 / 1.11 | 2.886 / 1.63 |
| 262,144 | 11.710 / 0.81 | 5.966 / 1.58 | 3.348 / 2.82 |
| 524,288 | 18.553 / 1.02 | 8.928 / 2.11 | 4.351 / 4.34 |

삼각형 524,288개에서 SIMD의 초당 처리량은 일반 Wasm의 **2.05배**입니다. 위 예제 목록의 배수는 JS와 일반 Wasm을 비교한 값입니다.

각 칸은 **시간(ms) / 유효 입력 처리량(GB/s)**입니다. 처리량은 삼각형당 36바이트를 전체 계산 시간으로 나눈 값으로, 작업 버퍼 접근은 제외하며 실제 RAM 대역폭과 구분됩니다. [측정 코드](examples/tools/mesh-voxels.js)는 실행 순서를 바꾸며 매 단계 점유 격자의 일치를 검사합니다. 12회 예열 후 50회 측정한 중앙값이며 메시 생성과 그리기는 제외합니다. Windows x64 · Ryzen AI Max+ 395 · Node.js 26.12.1 · [측정 데이터](docs/mesh-voxels.json)

레이 트레이싱과 패스 트레이싱에서는 구체나 빛나는 광원을 드래그하면 반사와 그림자가 실시간으로 바뀝니다. 빈 곳을 드래그하면 회전하고, Shift + 드래그로 화면을 이동합니다. 휠이나 두 손가락으로 확대·축소합니다. 더블클릭이나 `Home`은 시점만, **장면 초기화**는 물체와 광원까지 원래 위치로 되돌립니다.
**도시 컬링**은 좌우로 드래그하면 회전하고 위아래로 움직이면 전후로 이동합니다. 미니맵에서 시야각과 표시·가림·시야 밖 상태를 확인하고 시야, 가림, 뒷면 검사를 각각 전환할 수 있습니다.

**GI 예제 4개**에서 광원이나 상자를 드래그하면 그림자와 한 번 반사된 간접광이 이동 중에도 갱신됩니다. 배경 드래그 또는 Shift+드래그로 시점을 회전하고, 휠로 확대·축소하고, 더블클릭으로 시점을 초기화합니다. 바닥의 직접광은 160×160, 간접광은 기본 32×32로 따로 계산합니다. 부드러운 그림자는 근사 방식이며 SVOGI, SDFGI, 프로브에서는 복셀 단위로 점유 상태가 바뀝니다.

**상자 이동 성능 · GI 해상도 32**

아래 갤러리의 배수는 물체가 고정된 상태에서 측정했습니다. 별도의 [이동 벤치마크](examples/tools/lighting-motion.js)는 상자 이동, 복셀 데이터 재구축, 가시성 및 조명 갱신을 포함합니다. Wasm 시간에는 공통 JS 장면 준비도 들어갑니다. Node.js에서 50회 예열 후 200회 측정한 중앙값입니다. 마지막 열은 [Chromium](tests/browser/lighting.mjs)에서 15회 예열 후 60프레임을 별도로 측정한 중앙값으로, 960×540 화면 그리기와 픽셀 읽기까지 포함합니다.

| GI | Wasm 계산 | JS 계산 | Chromium 프레임 |
| --- | ---: | ---: | ---: |
| VXGI | 0.3540 ms | 0.4515 ms | 8.75 ms |
| SVOGI | 0.988 ms | 1.262 ms | 9.1 ms |
| SDFGI | 3.082 ms | 3.137 ms | 11.5 ms |
| Voxel probes | 0.341 ms | 0.482 ms | 8.0 ms |

[VXGI 측정값](examples/tools/vxgi-motion.js)은 6회 반복한 중앙값입니다.

### RGBA 시험 패턴에 적용한 가우시안 흐림

단위는 프레임당 밀리초입니다.

| 해상도 | JS | Wasm 스칼라 | Wasm SIMD | 스칼라 ÷ SIMD |
| --- | ---: | ---: | ---: | ---: |
| 1280 × 720 | 14.171 | 5.548 | 1.151 | 4.82× |
| 1920 × 1080 | 46.164 | 12.544 | 3.279 | 3.83× |
| 3840 × 2160 | 185.033 | 50.385 | 13.342 | 3.78× |

Windows x64, Node.js 26.12.1에서 기본 빌드로 화면 표시를 제외하고 측정했습니다. 예열 12프레임 후 25프레임의 중앙값을 구하고, 5회 반복한 결과의 중앙값을 표시했습니다. 별도의 소벨 필터는 흐림 계산을 건너뛰며, 720p에서 SIMD 실행 시간이 1.333 ms로 줄었습니다.

내 기기에서 측정 · [Wasm 스칼라](https://multteog.github.io/cupbokki/example-image/?lang=ko&bench=1&variant=scalar) · [Wasm SIMD](https://multteog.github.io/cupbokki/example-image/?lang=ko&bench=1&variant=simd)

### 기본 빌드의 실행 시간

| 3D 물리 · 강체 4,000개 | 2D 길 찾기 · 내비게이션 메시 |
| :---: | :---: |
| [![3D 물리 · 강체 4,000개](docs/screenshots/physics-3d.png)](https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=ko) | [![2D 길 찾기 · 내비게이션 메시](docs/screenshots/pathfinding-2d.png)](https://multteog.github.io/cupbokki/example-pathfinding-2d/index.html?lang=ko&variant=mesh) |

| 예제 | 단계당 작업량 | Wasm 크기(바이트) | 중앙값 | 95백분위 |
| --- | ---: | ---: | ---: | ---: |
| [2D 유체](examples/example-fluid-2d/scene.bokki) | 입자 16,000개 | 6,568 | 4.060 ms | 4.278 ms |
| [3D 천](examples/example-cloth-3d/scene.bokki) | 입자 16,384개 | 8,766 | 0.941 ms | 0.955 ms |
| [3D 물리](examples/example-physics-3d/scene.bokki) | 강체 4,000개 | 19,664 | 2.077 ms | 2.885 ms |
| [2D 길 찾기](examples/example-pathfinding-2d/scene.bokki) | 경로 질의 512개 | 18,035 | 9.068 ms | 10.322 ms |

AMD Ryzen AI Max+ 395, Windows x64, Node.js 26.12.1에서 한 번 측정했습니다. 시드 1로 50단계 예열 후 200단계를 측정했습니다. 시간은 초기화와 렌더링을 제외한 시뮬레이션 한 단계 기준이며 환경에 따라 달라집니다. [측정 원자료](docs/benchmarks.json)

<details>
<summary>측정 재현 방법</summary>

루트에서 예제를 빌드한 뒤 벤치를 실행하거나 [127.0.0.1:8377](http://127.0.0.1:8377/?lang=ko)에서 예제를 열어 보세요. macOS와 Linux에서는 먼저 `export CUPBOKKI="$PWD/cupbokki"`를 실행합니다.

```sh
node examples/tools/build.js
node examples/tools/bench_wasm.js
node examples/tools/serve.js
```

</details>

### 배포 전 확인

다운로드한 `v0.1.0-rc.2` 실행 파일에서 `--safe`, `--opt-report`, 실험적 `--optimize 2`를 사용할 수 있습니다. `cupbokki --version`으로 실행 중인 버전을 확인하세요.

`--safe`는 실행 중 배열·슬라이스 범위, null 접근, 인덱스 계산의 주소 넘침을 검사합니다. 검사에 실패하면 해당 호출이 중단됩니다. 원시 포인터에는 길이 정보가 없습니다. 외부 버퍼는 호스트에서 길이를 확인하고 슬라이스로 전달하세요.

`--opt-report`는 반복문별 최적화 결과와 제외 사유를 JSON 한 줄씩 출력합니다. CI는 컴파일·Wasm 실행 시간을 추적하고 Chromium, Firefox, WebKit에서 예제를 실행합니다. Linux·Windows 실행 파일은 버전과 SHA-256을 대조한 뒤 묶습니다. macOS 실기 검증은 별도로 진행합니다. [호환성 정책과 검사 범위](docs/deployment.md)

```sh
cupbokki kernel.bokki --safe --validate
cupbokki kernel.bokki --safe --optimize 2 --opt-report --validate > loops.jsonl
```

### 실험적 반복문 최적화

`cupbokki kernel.bokki --optimize 2 --validate`를 실행하면 반복마다 값이 같은 계산을 루프 밖으로 옮기고, 조건에 맞는 배열 연산을 자동으로 벡터화합니다. SIMD 명령이 생성되면 실행 환경도 SIMD를 지원해야 합니다. 기본값은 1입니다.

## WebGL2로 부드럽게 표현한 표면

이웃한 삼각형이 공유하는 정점에서 법선과 색을 보간합니다. 아래 지형과 천 예제에는 같은 조명을 적용했습니다.

[![3D 지형](docs/screenshots/terrain-3d.png)](https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=ko)

Chrome 헤드리스의 SwiftShader에서 880 × 504로 측정한 렌더링 시간 중앙값은 천 **15.65 ms**, 물리 **90.29 ms**입니다. 5프레임 예열 후 30프레임을 측정했으며 화면 동기화 비용을 포함하고 시뮬레이션은 제외했습니다. [렌더링 원자료](docs/render-benchmarks.json)

## 언어와 도구의 특징

- **키워드 10개.** 정적 타입을 사용하는 함수, 구조체, 포인터, 배열 뷰를 지원합니다. 숫자 타입을 바꿀 때는 변환을 명시합니다.
- **SIMD와 메모리 관리.** 128비트 벡터로 계산하고, `heap`으로 메모리를 한꺼번에 비우거나 `allocator`로 개별 할당을 해제합니다. 표준 모듈은 실행 파일에 포함됩니다.
- **두 가지 입력 형식.** `.wat`를 직접 조립하거나 bokki가 생성한 명령을 확인할 수 있습니다. `--jobs`로 작업자 수를 바꿔도 출력 바이트는 같습니다.
- **개발 도구.** [간결한 참조 문서](docs/reference.txt)로 문법과 API를 확인할 수 있습니다. `./cupbokki speed.bokki --check --diagnostics json`은 파일을 만들지 않고 표준 오류로 JSON 진단을 출력합니다.

<details>
<summary>소스에서 빌드하기</summary>

저장소 루트에서 **Go 1.27 이상**으로 빌드합니다.

[기본 CI](.github/workflows/verify.yml)는 Linux와 Windows에서 `CGO_ENABLED=0`으로 시험합니다. [macOS 시험](.github/workflows/macos.yml)은 별도로 실행하며, 해당 아키텍처에서 검증한 파일만 [릴리스](https://github.com/multteog/cupbokki/releases/tag/v0.1.0-rc.2)에 추가합니다.

```sh
go build ./command/cupbokki
```

CLI를 설치하려면 다음 명령을 실행하세요.

```sh
go install github.com/multteog/cupbokki/command/cupbokki@v0.1.0-rc.2
```

</details>

## 검증과 참고 자료

[함수 2,000개 WAT 벤치](internal/wat/benchmark_test.go)에서 조립 **4.91 ms**, 텍스트 출력 **3.29 ms**를 기록했습니다. Go 1.27.5, GOMAXPROCS=32에서 각각 100회씩 9번 측정한 평균 시간의 중앙값입니다.

[크기 회귀 시험](tests/size_corpus/)의 프로그램 13개를 컴파일한 결과는 총 **30,688바이트**입니다. [WebAssembly 공식 시험 묶음](tests/specification/README.md)에서 선정한 155개 파일의 명령 **54,099건**이 모두 통과했습니다. 이 검사를 재현하려면 Node.js와 안내된 버전의 시험 묶음을 준비합니다.

[예제 검증](tests/quality/examples.mjs)에서는 50개 작업을 각각 두 가지 입력 크기로 실행해 내보낸 상태, 그릴 요소 수, 출력 버퍼를 비교합니다. 저장한 상태에 없는 지형 메시와 광선이 맞힌 삼각형 ID도 확인합니다.

```sh
go test -count=1 ./...
```

[표준 라이브러리](docs/standard-library.md) · [JavaScript 연동](docs/javascript-host.md) · [C 코드 이식](docs/porting-from-c.md) · [진단 코드](docs/diagnostics.md)

**0.1.0-rc.2 · 정식 출시 전** · [MIT](LICENSE) © 2026 multteog · [외부 코드 고지](THIRD_PARTY_NOTICES.md)
