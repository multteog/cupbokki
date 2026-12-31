<div align="center">

<img src="examples/paper-cup.svg" width="116" height="116" alt="CUPBOKKI">

[English](README.md) &nbsp; · &nbsp; **한국어** &nbsp; · &nbsp; [日本語](README.ja.md) &nbsp; · &nbsp; [简体中文](README.zh-CN.md)

# CUPBOKKI

**실행 파일 하나로 WebAssembly 파일을 만듭니다.**<br>CUPBOKKI는 **bokki 스크립트** 또는 **WAT**를 `.wasm` 파일로 변환합니다.

[실행 파일 다운로드](#실행-파일-다운로드) · [웹 예제 모음](https://multteog.github.io/cupbokki/?lang=ko) · [측정 결과](#예제-실행-시간) · [언어 명세](docs/language.md) · [명령줄과 Go API](docs/command-line.md)

<a href="https://multteog.github.io/cupbokki/example-voxel-ao/index.html?lang=ko"><img src="docs/screenshots/voxel-ao.png" width="31%" alt="복셀 가속 주변광 차폐"></a>&nbsp; <a href="https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=ko"><img src="docs/screenshots/rasterizer.png" width="31%" alt="CPU 조명과 반사"></a>&nbsp; <a href="https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=ko"><img src="docs/screenshots/fluid-2d.png" width="31%" alt="2D 유체"></a>

</div>

별도의 빌드 환경을 준비하지 않고도 Wasm을 간편하게 만들 수 있도록 개발했습니다. Wasm 실행 속도를 높이는 것이 주된 목표는 아닙니다. 예제의 배수는 JavaScript와 WebAssembly 두 구현의 실행 시간을 비교한 값입니다.

## 실행 파일 다운로드

표준 모듈은 실행 파일에 들어 있습니다. Wasm을 만들 때 Go, C 컴파일러, Node.js를 설치할 필요가 없습니다. 아래 JavaScript 예제를 터미널에서 실행할 때만 Node.js를 사용합니다.

| 운영체제 | 실행 파일 |
| --- | --- |
| Windows x64 | [cupbokki.exe](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.7/cupbokki.exe) |
| Linux x64 | [cupbokki](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.7/cupbokki) |
| macOS Apple Silicon (ARM64) | [cupbokki-macos-arm64](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.7/cupbokki-macos-arm64) · [SHA-256](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.7/cupbokki-macos-arm64.sha256) |
| macOS Intel | [cupbokki-macos-amd64](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.7/cupbokki-macos-amd64) · [SHA-256](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.7/cupbokki-macos-amd64.sha256) |
| Linux ARM64 | [cupbokki-linux-arm64](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.7/cupbokki-linux-arm64) |

[v0.1.0-rc.7](https://github.com/multteog/cupbokki/releases/tag/v0.1.0-rc.7) · [SHA-256](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.7/SHA256SUMS)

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

**macOS Apple Silicon (ARM64)**

```sh
shasum -a 256 -c cupbokki-macos-arm64.sha256
chmod +x cupbokki-macos-arm64
./cupbokki-macos-arm64 speed.bokki
```

**macOS Intel**

```sh
shasum -a 256 -c cupbokki-macos-amd64.sha256
chmod +x cupbokki-macos-amd64
./cupbokki-macos-amd64 speed.bokki
```

**Linux ARM64**

```sh
chmod +x cupbokki-linux-arm64
./cupbokki-linux-arm64 speed.bokki
```

<details>
<summary>Node.js에서 결과 확인하기</summary>

다음 코드를 같은 폴더에 `check.mjs`로 저장하고 `node check.mjs`를 실행하면 `5`가 출력됩니다.

```js
import { readFileSync } from 'node:fs';
const bytes = readFileSync('speed.wasm');
const instance = new WebAssembly.Instance(new WebAssembly.Module(bytes));
console.log(instance.exports.speed(3, 4));
```

</details>

### JavaScript에서 호출하기

컴파일 명령에 `--js`를 붙이면 `speed.mjs`도 생성됩니다. `speed.wasm`과 같은 폴더에 두고 아래 코드를 `run.mjs`로 저장하세요. `node run.mjs`를 실행하면 `5`가 출력됩니다.

```js
import createSpeed from './speed.mjs';
const math = await createSpeed();
console.log(math.speed(3, 4));
```

타입 선언도 필요하면 `--typescript`를 사용합니다. 개발 중에는 `--watch --debug --js`로 변경된 파일에 의존하는 모듈을 다시 빌드하고, 지원하는 Wasm 오류의 소스 위치를 확인할 수 있습니다. [바인딩](docs/javascript-host.md#generated-bindings) · [호환성](docs/compatibility.md)

## 예제 24개

**[웹 예제 모음 ↗](https://multteog.github.io/cupbokki/?lang=ko)** · 분류를 고르거나 이름을 검색하고 미리보기를 누르면 브라우저에서 바로 실행됩니다.

**[CPU 조명과 반사](https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=ko)** · 산호색 구를 끌어 옮기고 배경을 드래그해 시점을 돌릴 수 있습니다. 각 효과는 값을 0으로 설정하면 꺼집니다. **실시간 JS / Wasm**은 현재 장면을 별도 워커에서 엔진별로 4회씩 측정합니다. 각 엔진이 두 번씩 먼저 실행되며, 엔진별 실행 시간의 중앙값과 배수를 표시합니다. ≈는 마지막 조작 전의 측정값입니다. 실시간 비교를 끄면 추가 CPU 부하가 사라집니다.

네 효과를 모두 켠 256 × 256 장면에서 CPU 한 단계의 중앙값은 JS 10.28ms, Wasm 9.30ms입니다. 모듈 크기는 7,974바이트입니다. 바닥 반사를 계산할 때 화면의 가로줄마다 깊이 범위를 구해 공유합니다. 두 엔진의 차이는 작아 브라우저와 시스템 부하에 따라 순서가 바뀔 수 있습니다.

**[복셀 가속 주변광 차폐](https://multteog.github.io/cupbokki/example-voxel-ao/index.html?lang=ko)** · 산호색 구를 끌고 주변광 차폐(AO), 직접광, 전체 조명을 번갈아 확인할 수 있습니다. 매 단계 CPU에서 128³ 격자를 갱신하고 주변광 32·64·128방향과 광원 16방향을 검사합니다. 초기 설정과 WebGL2 그리기는 측정에서 제외했습니다.

### JS와 Wasm 실행 시간 읽는 법

**JS ÷ Wasm**은 같은 작업을 한 단계 수행하는 데 걸린 JS 시간을 Wasm 시간으로 나눈 값입니다. **2배**라면 Wasm 구현이 절반의 시간에 작업을 마쳤다는 뜻입니다. **1배 미만**이면 JS 구현이 더 빨랐습니다.

이 배수는 해당 예제에서 JavaScript와 WebAssembly를 실행했을 때 나타난 차이입니다. **CUPBOKKI의 컴파일 속도나 최적화로 얻은 성능 향상률을 나타내지 않습니다.** 알고리즘과 메모리 배치, 입력 크기, 실행 엔진에 따라 결과가 달라집니다.

**B**를 누르면 구현을 전환하고, 배수를 누르면 전환 없이 비교합니다. 이 간이 측정은 선택한 입력 크기에서 기본 장면을 사용하며 그리기와 직접 편집한 상태는 제외합니다. 아래 표는 Node.js 측정 결과입니다.

<details>
<summary>갤러리 측정 조건과 편차</summary>

[갤러리 측정 자료](examples/results.json)는 Windows x64 · Ryzen AI Max+ 395 · Node.js 26.12.1에서 예제 24개, 구성 40개, 입력 조건 120개를 측정한 결과입니다. 시드 1로 매회 18단계 예열 후 30단계를 측정하고, 이를 5회 반복했습니다. 매 단계 JS와 Wasm의 실행 순서를 바꿨으며 그리기는 제외했습니다.

같은 회차의 JS 시간 중앙값을 Wasm 시간 중앙값으로 나눈 뒤, 배수 5개의 중앙값을 구했습니다. 각 행은 기본 모드에서 측정한 입력 크기 세 가지의 범위입니다. 같은 입력의 편차는 갤러리의 **자세히** 안에 있는 **회차별 배수 범위**에서 확인할 수 있습니다. 120개 조건에서 배수의 상대 범위(최댓값과 최솟값의 차이 ÷ 중앙값)의 중앙값은 2.29%였습니다. 12개 조건은 10%를 넘었습니다. 브라우저의 B 키는 별도의 간이 측정입니다. 각 회차 시작 직전 CPU 사용률은 12% 이하였습니다. 측정 작업을 포함한 사용률은 15개 설정에서 한 회차 이상 12%를 넘었습니다. 작은 차이에는 이 부하가 영향을 줄 수 있습니다.

</details>

| 미리보기 | 실행 | 관찰할 내용 | JS ÷ Wasm (시간) | 소스 |
| :---: | --- | --- | ---: | :---: |
| <a href="https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=ko"><img src="docs/screenshots/crowd-2d.png" width="144" alt="2D 군중 길 찾기"></a> | [▶ 2D 군중 길 찾기](https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=ko) | 목표를 지정하면 군중이 주황색 경로를 따라 서로를 피해 이동합니다. | 1.90–1.94× | [bokki](examples/example-crowd-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=ko"><img src="docs/screenshots/fluid-2d.png" width="144" alt="2D 유체"></a> | [▶ 2D 유체](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=ko) | 입자 16,000개가 만드는 파도 | 6.01–6.63× | [bokki](examples/example-fluid-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=ko"><img src="docs/screenshots/physics-2d.png" width="144" alt="2D 물리"></a> | [▶ 2D 물리](https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=ko) | 강체 10,000개의 충돌 | 2.54–2.71× | [bokki](examples/example-physics-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=ko"><img src="docs/screenshots/raycasting-2d.png" width="144" alt="2D 빛과 그림자"></a> | [▶ 2D 빛과 그림자](https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=ko) | 광선 65,536개로 계산한 그림자 경계 | 2.48–2.55× | [bokki](examples/example-raycasting-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-hills-3d/index.html?lang=ko"><img src="docs/screenshots/hills-3d.png" width="144" alt="3D 언덕 길 찾기"></a> | [▶ 3D 언덕 길 찾기](https://multteog.github.io/cupbokki/example-hills-3d/index.html?lang=ko) | 보행자가 경사로를 따라 이동하고 그 위로 새 떼가 날아오릅니다. | 1.76–1.82× | [bokki](examples/example-hills-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=ko"><img src="docs/screenshots/cloth-3d.png" width="144" alt="3D 천"></a> | [▶ 3D 천](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=ko) | 바람과 장력, 구체와의 충돌 | 5.48–5.60× | [bokki](examples/example-cloth-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=ko"><img src="docs/screenshots/physics-3d.png" width="144" alt="3D 물리"></a> | [▶ 3D 물리](https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=ko) | 구와 상자 4,000개가 부딪히며 쌓이는 모습 | 1.98–2.22× | [bokki](examples/example-physics-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=ko"><img src="docs/screenshots/raycasting-3d.png" width="144" alt="3D 광선 추적"></a> | [▶ 3D 광선 추적](https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=ko) | CPU로 그리는 움직이는 물체와 그림자 | 3.73–4.36× | [bokki](examples/example-raycasting-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-culling/index.html?lang=ko"><img src="docs/screenshots/culling.png" width="144" alt="도시 컬링"></a> | [▶ 도시 컬링](https://multteog.github.io/cupbokki/example-culling/index.html?lang=ko) | 시야각을 바꾸며 미니맵에서 건물의 가시성 확인 | 1.09–1.11× | [bokki](examples/example-culling/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=ko"><img src="docs/screenshots/pathtracing.png" width="144" alt="레이·패스 트레이싱"></a> | [▶ 레이·패스 트레이싱](https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=ko) | 구체나 조명을 드래그해 반사를 확인하고 손을 떼면 간접광이 누적됩니다. | 3.25–3.29× | [bokki](examples/example-pathtracing/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-sdfgi/index.html?lang=ko"><img src="docs/screenshots/sdfgi.png" width="144" alt="SDFGI · 거리장"></a> | [▶ SDFGI · 거리장](https://multteog.github.io/cupbokki/example-sdfgi/index.html?lang=ko) | 표면까지의 거리로 광선 이동 폭 조절 | 1.87–2.09× | [bokki](examples/example-sdfgi/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-voxel-ao/index.html?lang=ko"><img src="docs/screenshots/voxel-ao.png" width="144" alt="복셀 가속 주변광 차폐"></a> | [▶ 복셀 가속 주변광 차폐](https://multteog.github.io/cupbokki/example-voxel-ao/index.html?lang=ko) | 구를 움직이며 접촉부의 음영과 부드러운 그림자 관찰 | 1.32–1.40× | [bokki](examples/example-voxel-ao/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=ko"><img src="docs/screenshots/mesh-voxels.png" width="144" alt="동적 메시 복셀화"></a> | [▶ 동적 메시 복셀화](https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=ko) | 메시를 움직이며 128³ 격자의 복셀 단면 확인 | 1.58–1.87× | [bokki](examples/example-mesh-voxels/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=ko"><img src="docs/screenshots/rasterizer.png" width="144" alt="CPU 조명과 반사"></a> | [▶ CPU 조명과 반사](https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=ko) | 볼류메트릭 안개, 거울의 다중 반사, 바닥의 화면 공간 반사(SSR), 왁스의 표면하 산란 | 1.08–1.10× | [bokki](examples/example-rasterizer/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=ko"><img src="docs/screenshots/terrain-3d.png" width="144" alt="3D 지형"></a> | [▶ 3D 지형](https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=ko) | 프랙털 노이즈로 만든 부드러운 지형 | 2.60–2.78× | [bokki](examples/example-terrain-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-voxels/index.html?lang=ko"><img src="docs/screenshots/voxels.png" width="144" alt="복셀 지형"></a> | [▶ 복셀 지형](https://multteog.github.io/cupbokki/example-voxels/index.html?lang=ko) | 지형의 높이를 바꾸며 노출된 복셀 면 추출 | 1.41–1.43× | [bokki](examples/example-voxels/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-smoke/index.html?lang=ko"><img src="docs/screenshots/smoke.png" width="144" alt="3D 유체 · 연기"></a> | [▶ 3D 유체 · 연기](https://multteog.github.io/cupbokki/example-smoke/index.html?lang=ko) | 압력 보정을 적용한 3D 속도장에서 연기 발생기 이동 | 1.79–1.99× | [bokki](examples/example-smoke/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-image/index.html?lang=ko"><img src="docs/screenshots/image.png" width="144" alt="이미지 필터"></a> | [▶ 이미지 필터](https://multteog.github.io/cupbokki/example-image/index.html?lang=ko) | 사진을 놓고 드래그해 3×3 필터 전후 비교 | 2.55–2.57× | [bokki](examples/example-image/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fractal/index.html?lang=ko"><img src="docs/screenshots/fractal.png" width="144" alt="만델브로와 줄리아"></a> | [▶ 만델브로와 줄리아](https://multteog.github.io/cupbokki/example-fractal/index.html?lang=ko) | 드래그와 확대·축소로 탈출 시간 프랙탈 탐색 | 1.01–1.04× | [bokki](examples/example-fractal/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-reaction/index.html?lang=ko"><img src="docs/screenshots/reaction.png" width="144" alt="반응 확산"></a> | [▶ 반응 확산](https://multteog.github.io/cupbokki/example-reaction/index.html?lang=ko) | 물질을 그려 넣고 공급률과 감소율 조절 | 1.66–1.75× | [bokki](examples/example-reaction/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-neural/index.html?lang=ko"><img src="docs/screenshots/neural.png" width="144" alt="신경망 분류기"></a> | [▶ 신경망 분류기](https://multteog.github.io/cupbokki/example-neural/index.html?lang=ko) | 점에 분류를 지정하고 신경망의 결정 경계 관찰 | 1.23–1.23× | [bokki](examples/example-neural/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fft/index.html?lang=ko"><img src="docs/screenshots/fft.png" width="144" alt="오디오 스펙트럼 · FFT"></a> | [▶ 오디오 스펙트럼 · FFT](https://multteog.github.io/cupbokki/example-fft/index.html?lang=ko) | 신호 주파수를 바꾸며 기수 2 FFT 피크 관찰 | 2.08–2.71× | [bokki](examples/example-fft/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-compression/index.html?lang=ko"><img src="docs/screenshots/compression.png" width="144" alt="바이트 압축"></a> | [▶ 바이트 압축](https://multteog.github.io/cupbokki/example-compression/index.html?lang=ko) | 입력 패턴별 연속 길이와 LZ 참조 압축 비교 | 1.36–1.38× | [bokki](examples/example-compression/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-sorting/index.html?lang=ko"><img src="docs/screenshots/sorting.png" width="144" alt="정수 정렬"></a> | [▶ 정수 정렬](https://multteog.github.io/cupbokki/example-sorting/index.html?lang=ko) | 입력 분포를 바꾸며 기수 정렬과 병합 정렬 비교 | 1.13–1.52× | [bokki](examples/example-sorting/scene.bokki) |

### 장면 조작

- **광선·경로 추적** · 구체나 조명을 드래그해 반사를 확인하고 손을 떼면 간접광이 누적됩니다. 배경 드래그로 회전하고 Shift를 누른 채 드래그해 이동하며 휠로 확대합니다.
- **도시 컬링**은 좌우로 드래그하면 회전하고 위아래로 움직이면 전후로 이동합니다. 미니맵에서 시야각과 표시·가림·시야 밖 상태를 확인하고 시야, 가림, 뒷면 검사를 각각 전환할 수 있습니다.
- **SDFGI**에서 광원이나 상자를 드래그할 수 있습니다. 상자를 움직이면 거리장을 다시 만들고 그림자와 한 번 반사된 간접광을 갱신합니다.

## 예제 실행 시간

[컴파일 시간과 결과 파일 크기](#컴파일-시간과-결과-파일-크기) · [안전 검사와 최적화 옵션](#안전-검사와-최적화-옵션)

메시와 이미지 예제의 SIMD 코드는 직접 작성했습니다. **스칼라 ÷ SIMD**는 같은 설정으로 빌드한 두 Wasm 구현의 실행 시간 비율입니다. 이 값으로 컴파일러의 자동 벡터화 효과를 판단할 수는 없습니다.

### [▶ 동적 메시 복셀화](https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=ko)

메시를 드래그하고 단면을 조절한 뒤 **세 방식 비교**를 누릅니다. 세 방식 모두 128³ 격자에 정점 셀을 먼저 표시하고, 이미 채운 범위의 순회를 생략한 뒤 마지막에 비트 수를 셉니다. SIMD는 삼각형 네 개씩 좌표를 변환하고 같은 교차식을 YZ·ZX·XY 평면에서 동시에 계산합니다.

| 삼각형 수 | JS | Wasm | Wasm SIMD |
| ---: | ---: | ---: | ---: |
| 32,768 | 4.720 / 0.25 | 2.555 / 0.46 | 2.335 / 0.51 |
| 65,536 | 5.115 / 0.46 | 2.701 / 0.87 | 2.346 / 1.01 |
| 131,072 | 6.599 / 0.72 | 3.596 / 1.31 | 2.913 / 1.62 |
| 262,144 | 8.251 / 1.14 | 4.954 / 1.90 | 3.444 / 2.74 |
| 524,288 | 12.352 / 1.53 | 7.812 / 2.42 | 4.809 / 3.92 |

일반 Wasm 시간을 SIMD 시간으로 나눈 값은 **1.09–1.63×**입니다. 위 목록은 JS와 일반 Wasm을 비교합니다. 두 경로가 5,015바이트 모듈 하나를 공유합니다. SIMD는 격자 순회가 필요한 삼각형만 벡터에서 좌표를 꺼냅니다.

각 칸은 **시간(ms) / 유효 입력 처리량(GB/s)**입니다. 삼각형당 입력 36바이트만 계산하며 작업 버퍼 접근과 실제 RAM 대역폭은 측정하지 않습니다. [측정 코드](examples/tools/mesh-voxels.js)는 세 엔진의 실행 순서 6가지를 순환하고 매 단계 점유 격자가 일치하는지 검사합니다. 메시 생성과 그리기를 제외하고 30회 예열 후 60회 측정했습니다. 이를 5회 반복해 각 회차 중앙값의 중앙값을 표시했습니다. [측정 자료](docs/mesh-voxels.json)

삼각형 524,288개에서 SIMD 시간의 회차별 중앙값은 4.771–4.950 ms, 같은 회차의 일반 Wasm ÷ SIMD는 1.61–1.63×였습니다.

### RGBA 시험 패턴에 적용한 가우시안 흐림

단위는 프레임당 밀리초입니다.

| 해상도 | JS | Wasm 스칼라 | Wasm SIMD | 스칼라 ÷ SIMD |
| --- | ---: | ---: | ---: | ---: |
| 1280 × 720 | 22.177 | 6.039 | 1.595 | 3.76× |
| 1920 × 1080 | 34.820 | 13.562 | 3.567 | 3.81× |
| 3840 × 2160 | 130.987 | 51.717 | 13.587 | 3.86× |

[세 엔진 측정](docs/image-benchmark.json)은 기본 빌드로 화면 표시를 제외하고 18프레임 예열 후 30프레임을 측정했습니다. 회차별 시간 중앙값과 배수를 각각 5회분의 중앙값으로 요약했습니다.

내 기기에서 측정 · [Wasm 스칼라](https://multteog.github.io/cupbokki/example-image/?lang=ko&bench=1&variant=scalar) · [Wasm SIMD](https://multteog.github.io/cupbokki/example-image/?lang=ko&bench=1&variant=simd)

### SDFGI에서 물체를 움직일 때

위 갤러리의 배수는 물체가 고정된 상태에서 측정했습니다. 별도의 [이동 벤치마크](examples/tools/lighting-motion.js)는 상자 이동, 복셀 데이터 재구축, 가시성 및 조명 갱신을 포함합니다. Wasm 시간에는 공통 JS 장면 준비도 들어갑니다. [Node.js 측정값](docs/lighting-motion.json)은 50회 예열 후 200회 측정한 중앙값 5개의 중앙값입니다. 마지막 열은 [Chromium](tests/browser/lighting.mjs)에서 15회 예열 후 60프레임을 별도로 측정한 중앙값으로, 960×540 화면 그리기와 픽셀 읽기까지 포함합니다.

| GI | Wasm 계산 | JS 계산 | Chromium 프레임 |
| --- | ---: | ---: | ---: |
| SDFGI | 1.819 ms | 1.856 ms | 6.90 ms |

### 기본 설정으로 만든 Wasm의 단계별 실행 시간

| 예제 | 단계당 작업량 | Wasm 크기(바이트) | 중앙값 | 95백분위 |
| --- | ---: | ---: | ---: | ---: |
| [2D 유체](examples/example-fluid-2d/scene.bokki) | 입자 16,000개 | 6,528 | 4.270 ms | 4.567 ms |
| [3D 천](examples/example-cloth-3d/scene.bokki) | 입자 16,384개 | 8,762 | 1.024 ms | 1.113 ms |
| [3D 물리](examples/example-physics-3d/scene.bokki) | 강체 4,000개 | 19,432 | 2.242 ms | 3.183 ms |
| [2D 군중 길 찾기](examples/example-crowd-2d/scene.bokki) | 20,000명 | 17,376 | 5.480 ms | 7.562 ms |

시드 1로 50단계 예열 후 200단계를 측정하고 5회 반복했습니다. 각 열은 회차별 해당 통계의 중앙값입니다. 초기화와 그리기는 제외했습니다. [측정 자료](docs/benchmarks.json)

<details>
<summary>연속 실행과 메모리 사용량</summary>

군중 이동·물리·레이 캐스팅 18개 모드를 [600단계씩 시험](tests/quality/game-stability.mjs)했습니다. 검사 지점 198곳에서 레벨 1과 2의 결과가 일치했습니다. 군중 이동과 언덕 탐색 6개 모드에서는 레벨 1에서 저장한 상태를 레벨 2에서 이어 실행한 결과도 확인했습니다. Wasm 선형 메모리는 초기 크기를 유지했습니다. 중간 입력과 시드 37을 사용했으며 화면을 그리는 시간은 제외했습니다. 레벨 2에서 단계별 CPU 시간의 95백분위수가 16.67ms를 넘은 모드는 4개였습니다.

</details>

<details>
<summary>예제 실행 시간 재측정</summary>

루트에서 예제를 빌드한 뒤 벤치를 실행하거나 [127.0.0.1:8377](http://127.0.0.1:8377/?lang=ko)에서 예제를 열어 보세요. macOS와 Linux에서는 먼저 `export CUPBOKKI="$PWD/cupbokki"`를 실행합니다.

```sh
node examples/tools/build.js
node examples/tools/collect.js --wait-for-idle
node examples/tools/mesh-voxels.js
node examples/tools/image-benchmark.js
node examples/tools/lighting-motion.js
node examples/tools/bench_wasm.js
node examples/tools/serve.js
```

</details>

## 컴파일 시간과 결과 파일 크기

예제 24개를 모두 컴파일하고 검증하는 데 걸린 시간과 생성된 파일 크기입니다. 예제 실행 시간은 포함하지 않습니다.

| 설정 | 컴파일 및 검증 | Wasm 바이트 | gzip 바이트 |
| --- | ---: | ---: | ---: |
| 갤러리 기본 설정 | 21.47 ms | 150,315 | 69,871 |
| 레벨 2 | 28.62 ms | 147,814 | 70,743 |
| 레벨 2 + PGO | 28.96 ms | 147,797 | 71,002 |

Windows x64 · Ryzen AI Max+ 395 환경에서 소스를 메모리에 캐시하고 작업자 1개로 측정했습니다. 예제 전체를 회차마다 12번씩 빌드한 뒤 10회차의 평균 소요 시간 중 중앙값을 구했습니다. 용량은 모듈 24개를 한 번씩 합산했으며 마지막 열은 파일별 gzip 레벨 9 기준입니다. PGO는 모드마다 최소 입력과 시드 2로 12단계씩 학습했습니다. 학습 시간과 프로파일 파일을 읽는 시간은 제외했습니다. 파일 크기와 실행 시간은 별도로 확인해야 합니다. CPU 조명과 반사 예제에는 PGO 빌드를 제외하고 `--shrink`를 적용했습니다.

표의 시간은 한 프로세스 안에서 반복 빌드한 결과입니다. CLI를 한 번 실행할 때는 프로세스 시작과 파일 입출력 시간도 듭니다. [컴파일 시간 측정 방법](docs/loop-benchmarks.md)

## 안전 검사와 최적화 옵션

실행 파일 버전은 `cupbokki --version`으로 확인합니다. 아래 명령은 **v0.1.0-rc.7** 기준입니다.

`--safe`는 실행 중 배열·슬라이스 범위, null 접근, 인덱스 계산의 주소 넘침을 검사합니다. 검사에 실패하면 해당 호출이 중단됩니다. 원시 포인터에는 길이 정보가 없습니다. 외부 버퍼는 호스트에서 길이를 확인하고 슬라이스로 전달하세요.

```sh
cupbokki speed.bokki --safe --validate
cupbokki examples/example-compression/scene.bokki --optimize 2 --opt-report --validate > loops.jsonl
```

<details>
<summary>레벨 2와 프로파일 기반 최적화</summary>

기본값은 레벨 1입니다. 레벨 2는 분기 전후에 어떤 값이 사용되는지 추적하고(SSA), 메모리 접근 범위가 겹치는지 검사하며, 반복되는 인덱스 계산을 재사용합니다. 배열 반복문과 서로 독립적인 스칼라 연산 묶음(SLP)을 벡터화할 수 있습니다. SIMD 명령이 있는 모듈은 실행 환경에서도 SIMD를 지원해야 합니다.

[레벨 2 반복문 최적화](docs/loop-benchmarks.md#inner-loops-branches-and-indexed-reads)는 조건부 저장과 간접 조회, 최대 네 개의 출력 배열을 지원합니다. 누적합은 독립적인 항을 병렬로 계산하고 원래 순서대로 더할 수 있습니다. 반복이 짧거나 버퍼가 겹치거나 앞선 결과가 필요한 경우 스칼라로 처리할 수 있습니다.

**데이터 기반 처리**에서는 테이블과 속성별 배열을 선형 메모리에 두고 JavaScript에서 위치, 개수, 설정값을 전달해 한 번에 여러 항목을 처리합니다. [FFT](examples/example-fft/scene.bokki)는 계수를 연속으로 배치하고 레벨 2를 사용합니다. [3D 연기](examples/example-smoke/scene.bokki)는 내부 셀만 행 단위로 순회하며 압력 갱신 순서를 유지합니다. [메모리 배치와 호스트 연동](docs/data-oriented.md)

레벨 2는 구조체의 필드를 SIMD 레지스터에서 분리하고(SoA), 독립된 두 연산을 별도 반복문으로 나누며, 행렬의 순회 순서를 바꿀 수 있습니다. 호스트에서 보는 메모리 배치는 유지됩니다. `--opt-report`에 각각 `soa`, `distributed`, `interchanged`로 표시됩니다. [적용 조건과 전용 시험](docs/loop-benchmarks.md#layout-and-iteration-order)

`loops.jsonl`에는 반복문별 판단이 기록됩니다. SLP와 직접 작성한 SIMD는 반복문 자동 벡터화 건수에서 제외됩니다. [프로파일 기반 최적화](docs/profile.md)는 `--profile-generate`로 만든 모듈을 실행해 함수 호출과 반복 조건 검사 횟수를 수집하고 `--profile-use counts.json`으로 다시 빌드합니다. 이 정보로 인라이닝과 반복문의 분기 배치를 정합니다. 배포용 모듈에는 카운터가 남지 않습니다. [최적화 방식](docs/loop-benchmarks.md)

</details>

## 언어와 도구의 특징

- **bokki 스크립트.** 열거형, `switch`, `for`, 필드 순서에 따른 구조체 초기화를 지원합니다. 숫자 타입 변환은 명시합니다.
- **SIMD와 메모리 관리.** 128비트 벡터로 계산하고, `heap`으로 메모리를 한꺼번에 비우거나 `allocator`로 개별 할당을 해제합니다. 표준 모듈은 실행 파일에 포함됩니다.
- **두 가지 입력 형식.** `.wat`를 직접 조립하거나 bokki가 생성한 명령을 확인할 수 있습니다. `--jobs`로 작업자 수를 바꿔도 출력 바이트는 같습니다.
- **개발 도구.** [간결한 참조 문서](docs/reference.txt)로 문법과 API를 확인할 수 있습니다. `./cupbokki speed.bokki --check --diagnostics json`은 파일을 만들지 않고 표준 오류로 JSON 진단을 출력합니다.

<details>
<summary>소스에서 빌드하기</summary>

갤러리를 재현하려면 Go 1.27 이상으로 `v0.1.0-rc.7` 소스를 빌드합니다.

[기본 CI](.github/workflows/verify.yml)는 Linux와 Windows에서 `CGO_ENABLED=0`으로 시험합니다. [macOS 시험](.github/workflows/macos.yml)은 별도로 실행하며, 해당 아키텍처에서 검증한 파일만 [릴리스](https://github.com/multteog/cupbokki/releases/tag/v0.1.0-rc.7)에 추가합니다.

```sh
go build ./command/cupbokki
```

Go로 태그가 지정된 사전 릴리스를 설치하는 명령입니다.

```sh
go install github.com/multteog/cupbokki/command/cupbokki@v0.1.0-rc.7
```

</details>

## 검증과 참고 자료

[크기 회귀 시험](tests/size_corpus/)의 프로그램 13개를 컴파일한 결과는 총 **30,673바이트**입니다. [WebAssembly 공식 시험 묶음](tests/specification/README.md)에서 선정한 155개 파일의 명령 **54,099건**이 모두 통과했습니다. 이 검사를 재현하려면 Node.js와 안내된 버전의 시험 묶음을 준비합니다.

[예제 검증](tests/quality/examples.mjs)에서는 40개 작업을 각각 두 가지 입력 크기로 실행해 내보낸 상태, 그릴 요소 수, 출력 버퍼를 비교합니다. 저장한 상태에 없는 지형 메시와 광선이 맞힌 삼각형 ID도 확인합니다.

```sh
go test -count=1 ./...
```

[표준 라이브러리](docs/standard-library.md) · [JavaScript 연동](docs/javascript-host.md) · [C 코드 이식](docs/porting-from-c.md) · [진단 코드](docs/diagnostics.md)

**0.1.0-rc.7 · 정식 출시 전** · [MIT](LICENSE) © 2026 multteog · [외부 코드 고지](THIRD_PARTY_NOTICES.md) · [전체 프로젝트](https://multteog.github.io/?lang=ko) · [사이트 저장소](https://github.com/multteog/multteog.github.io)
