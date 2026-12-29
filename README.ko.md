<div align="center">

<img src="examples/paper-cup.svg" width="116" height="116" alt="CUPBOKKI">

[English](README.md) &nbsp; · &nbsp; **한국어** &nbsp; · &nbsp; [日本語](README.ja.md) &nbsp; · &nbsp; [简体中文](README.zh-CN.md)

# CUPBOKKI

웹 앱에서 계산을 맡는 부분만 따로 작성해 WebAssembly로 옮기려고 만든 컴파일러입니다.<br>실행 파일 하나가 **bokki script** 또는 **WAT**를 `.wasm`으로 변환합니다.

[실행 파일 다운로드](#실행-파일-다운로드) · [예제 25개](https://multteog.github.io/cupbokki/?lang=ko) · [벤치마크](#예제로-측정한-성능) · [언어 명세](docs/language.md) · [명령줄과 Go API](docs/command-line.md)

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

## 예제 25개

| 2D 유체 · 입자 16,000개 | 3D 천 · 입자 16,384개 |
| :---: | :---: |
| [![2D 유체 · 입자 16,000개](docs/screenshots/fluid-2d.png)](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=ko) | [![3D 천 · 입자 16,384개](docs/screenshots/cloth-3d.png)](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=ko) |

왼쪽의 유체를 계산하는 Wasm 모듈은 **6,568바이트**, 오른쪽의 천을 계산하는 모듈은 **8,766바이트**입니다. 각 모듈은 계산 결과를 선형 메모리에 쓰고, WebGL2 렌더러는 형식화 배열로 그 값을 읽습니다. 용량은 시뮬레이션 모듈만 측정했습니다.

**[웹 예제 모음 열기](https://multteog.github.io/cupbokki/?lang=ko)** · 미리보기나 제목을 누르면 WebGL2를 지원하는 브라우저에서 바로 실행됩니다. 설치할 필요가 없습니다.

레이 트레이싱과 패스 트레이싱에서는 구체나 빛나는 광원을 드래그하면 반사와 그림자가 실시간으로 바뀝니다. 빈 곳을 드래그하면 회전하고, Shift + 드래그로 화면을 이동합니다. 휠이나 두 손가락으로 확대·축소합니다. 더블클릭이나 `Home`은 시점만, **장면 초기화**는 물체와 광원까지 원래 위치로 되돌립니다.
갤러리의 JS 비교는 `v0.1.0-rc.2` 기준입니다. 각 크기에서 같은 작업을 50회 예열하고 200회 측정했습니다. **JS ÷ Wasm**은 단계당 시간 중앙값의 비율이며, 표에는 크기별 최솟값과 최댓값을 표시합니다. 2×는 Wasm의 계산 시간이 JS의 절반이라는 뜻입니다. 화면 출력은 제외했습니다. [측정 원자료](examples/results.json)

| 미리보기 | 실행 | 관찰할 내용 | JS ÷ Wasm | 소스 |
| :---: | --- | --- | ---: | :---: |
| <a href="https://multteog.github.io/cupbokki/example-raytracing/index.html?lang=ko"><img src="docs/screenshots/raytracing.png" width="144" alt="레이 트레이싱"></a> | [▶ 레이 트레이싱](https://multteog.github.io/cupbokki/example-raytracing/index.html?lang=ko) | 거울 구의 반사와 부드러운 그림자 | 4.12–4.15× | [bokki](examples/example-raytracing/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=ko"><img src="docs/screenshots/pathtracing.png" width="144" alt="패스 트레이싱"></a> | [▶ 패스 트레이싱](https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=ko) | 간접광의 색 번짐과 노이즈 감소 | 2.24–2.27× | [bokki](examples/example-pathtracing/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=ko"><img src="docs/screenshots/fluid-2d.png" width="144" alt="2D 유체"></a> | [▶ 2D 유체](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=ko) | 입자 16,000개가 만드는 파도 | 7.25–7.53× | [bokki](examples/example-fluid-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=ko"><img src="docs/screenshots/cloth-3d.png" width="144" alt="3D 천"></a> | [▶ 3D 천](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=ko) | 바람과 장력, 구체와의 충돌 | 5.09–5.38× | [bokki](examples/example-cloth-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=ko"><img src="docs/screenshots/physics-2d.png" width="144" alt="2D 물리"></a> | [▶ 2D 물리](https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=ko) | 강체 10,000개의 충돌 | 2.75–2.88× | [bokki](examples/example-physics-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=ko"><img src="docs/screenshots/physics-3d.png" width="144" alt="3D 물리"></a> | [▶ 3D 물리](https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=ko) | 구와 상자 4,000개가 부딪히며 쌓이는 모습 | 2.92–3.36× | [bokki](examples/example-physics-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=ko"><img src="docs/screenshots/crowd-2d.png" width="144" alt="2D 군중"></a> | [▶ 2D 군중](https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=ko) | 교차로에서 서로를 피하는 20,000명 | 2.00–2.41× | [bokki](examples/example-crowd-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-crowd-3d/index.html?lang=ko"><img src="docs/screenshots/crowd-3d.png" width="144" alt="3D 군집"></a> | [▶ 3D 군집](https://multteog.github.io/cupbokki/example-crowd-3d/index.html?lang=ko) | 장애물과 포식자를 피하는 무리 | 4.17–4.93× | [bokki](examples/example-crowd-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-pathfinding-2d/index.html?lang=ko&amp;variant=mesh"><img src="docs/screenshots/pathfinding-2d.png" width="144" alt="2D 길 찾기"></a> | [▶ 2D 길 찾기](https://multteog.github.io/cupbokki/example-pathfinding-2d/index.html?lang=ko&variant=mesh) | 벽을 그려 내비게이션 메시 위의 경로 변경 | 1.15–1.17× | [bokki](examples/example-pathfinding-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-pathfinding-3d/index.html?lang=ko"><img src="docs/screenshots/pathfinding-3d.png" width="144" alt="3D 길 찾기"></a> | [▶ 3D 길 찾기](https://multteog.github.io/cupbokki/example-pathfinding-3d/index.html?lang=ko) | 높낮이가 있는 지형 위의 이동 경로 | 1.15–1.20× | [bokki](examples/example-pathfinding-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=ko"><img src="docs/screenshots/raycasting-2d.png" width="144" alt="2D 빛과 그림자"></a> | [▶ 2D 빛과 그림자](https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=ko) | 광선 65,536개로 계산한 그림자 경계 | 2.60–2.65× | [bokki](examples/example-raycasting-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=ko"><img src="docs/screenshots/raycasting-3d.png" width="144" alt="3D 광선 추적"></a> | [▶ 3D 광선 추적](https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=ko) | CPU로 그리는 움직이는 물체와 그림자 | 2.11–3.20× | [bokki](examples/example-raycasting-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=ko"><img src="docs/screenshots/terrain-3d.png" width="144" alt="3D 지형"></a> | [▶ 3D 지형](https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=ko) | 프랙털 노이즈로 만든 부드러운 지형 | 2.49–2.58× | [bokki](examples/example-terrain-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-template/index.html?lang=ko"><img src="docs/screenshots/template.png" width="144" alt="2D 중력"></a> | [▶ 2D 중력](https://multteog.github.io/cupbokki/example-template/index.html?lang=ko) | 입자 2,000개의 중력 상호작용을 담은 시작 예제 | 6.04–6.12× | [bokki](examples/example-template/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-template-3d/index.html?lang=ko"><img src="docs/screenshots/template-3d.png" width="144" alt="3D 입체 도형"></a> | [▶ 3D 입체 도형](https://multteog.github.io/cupbokki/example-template-3d/index.html?lang=ko) | 입체 도형이 튀어 오르는 시작 예제 | 2.01–3.51× | [bokki](examples/example-template-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-image/index.html?lang=ko"><img src="docs/screenshots/image.png" width="144" alt="이미지 필터"></a> | [▶ 이미지 필터](https://multteog.github.io/cupbokki/example-image/index.html?lang=ko) | 사진을 놓고 드래그해 3×3 필터 전후 비교 | 2.11–2.48× | [bokki](examples/example-image/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fractal/index.html?lang=ko"><img src="docs/screenshots/fractal.png" width="144" alt="만델브로와 줄리아"></a> | [▶ 만델브로와 줄리아](https://multteog.github.io/cupbokki/example-fractal/index.html?lang=ko) | 드래그와 확대·축소로 탈출 시간 프랙탈 탐색 | 1.03–1.13× | [bokki](examples/example-fractal/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-reaction/index.html?lang=ko"><img src="docs/screenshots/reaction.png" width="144" alt="반응 확산"></a> | [▶ 반응 확산](https://multteog.github.io/cupbokki/example-reaction/index.html?lang=ko) | 물질을 그려 넣고 공급률과 감소율 조절 | 1.27–1.32× | [bokki](examples/example-reaction/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=ko"><img src="docs/screenshots/rasterizer.png" width="144" alt="소프트웨어 래스터라이저"></a> | [▶ 소프트웨어 래스터라이저](https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=ko) | 드래그로 CPU 그림자 맵과 텍스처를 적용한 메시 회전 | 1.01–1.16× | [bokki](examples/example-rasterizer/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-neural/index.html?lang=ko"><img src="docs/screenshots/neural.png" width="144" alt="신경망 분류기"></a> | [▶ 신경망 분류기](https://multteog.github.io/cupbokki/example-neural/index.html?lang=ko) | 점에 분류를 지정하고 신경망의 결정 경계 관찰 | 1.19–1.82× | [bokki](examples/example-neural/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fft/index.html?lang=ko"><img src="docs/screenshots/fft.png" width="144" alt="오디오 스펙트럼 · FFT"></a> | [▶ 오디오 스펙트럼 · FFT](https://multteog.github.io/cupbokki/example-fft/index.html?lang=ko) | 신호 주파수를 바꾸며 기수 2 FFT 피크 관찰 | 1.30–1.61× | [bokki](examples/example-fft/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-compression/index.html?lang=ko"><img src="docs/screenshots/compression.png" width="144" alt="바이트 압축"></a> | [▶ 바이트 압축](https://multteog.github.io/cupbokki/example-compression/index.html?lang=ko) | 입력 패턴별 연속 길이와 LZ 참조 압축 비교 | 1.04–1.07× | [bokki](examples/example-compression/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-sorting/index.html?lang=ko"><img src="docs/screenshots/sorting.png" width="144" alt="정수 정렬"></a> | [▶ 정수 정렬](https://multteog.github.io/cupbokki/example-sorting/index.html?lang=ko) | 입력 분포를 바꾸며 기수 정렬과 병합 정렬 비교 | 1.51–1.71× | [bokki](examples/example-sorting/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-voxels/index.html?lang=ko"><img src="docs/screenshots/voxels.png" width="144" alt="복셀 지형"></a> | [▶ 복셀 지형](https://multteog.github.io/cupbokki/example-voxels/index.html?lang=ko) | 지형의 높이를 바꾸며 노출된 복셀 면 추출 | 1.20–1.24× | [bokki](examples/example-voxels/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-smoke/index.html?lang=ko"><img src="docs/screenshots/smoke.png" width="144" alt="3D 유체 · 연기"></a> | [▶ 3D 유체 · 연기](https://multteog.github.io/cupbokki/example-smoke/index.html?lang=ko) | 압력 보정을 적용한 3D 속도장에서 연기 발생기 이동 | 1.29–1.36× | [bokki](examples/example-smoke/scene.bokki) |

만델브로와 복셀 지형은 10단계씩 묶어 JS와 Wasm의 실행 순서를 번갈아 바꾸며 다시 측정했습니다. 나머지 행은 기존 측정값입니다. 프랙탈 수치는 만델브로 초기 화면 기준입니다. 두 엔진 모두 중심의 심장 모양 영역과 주기 2 원 내부의 반복을 생략하고, 좌표가 정확히 대칭인 행을 재사용합니다. 복셀은 격자를 층별로 채웁니다. Wasm은 SIMD로 인접한 픽셀이나 셀 두 개를 함께 처리합니다.

### RGBA 시험 패턴에 적용한 가우시안 흐림

SIMD 필터는 3×3 영역에서 두 열을 유지하고 픽셀마다 새 열 하나만 읽습니다. 두 방식을 포함한 Wasm 모듈은 1,506 → 1,369바이트로 줄었습니다. gzip 레벨 9로 압축한 크기는 795 → 826바이트로 늘었습니다. 표는 `0c4365f`와 개선 후의 프레임당 시간(ms)을 비교합니다. 마지막 열은 개선 후 시간으로 계산했습니다.

| 해상도 | JS | Wasm 스칼라 | Wasm SIMD | 스칼라 ÷ SIMD |
| --- | ---: | ---: | ---: | ---: |
| 1280 × 720 | 21.130 → 14.171 | 5.891 → 5.548 | 1.731 → 1.151 | 4.82× |
| 1920 × 1080 | 48.322 → 46.164 | 13.271 → 12.544 | 4.266 → 3.279 | 3.83× |
| 3840 × 2160 | 193.791 → 185.033 | 52.881 → 50.385 | 17.180 → 13.342 | 3.78× |

Windows x64, Node.js 26.12.1에서 기본 빌드로 화면 표시를 제외하고 측정했습니다. 예열 12프레임 후 25프레임의 중앙값을 구하고, 5회 반복한 결과의 중앙값을 표시했습니다. 별도의 소벨 필터는 흐림 계산을 건너뛰며, 720p에서 SIMD 실행 시간이 3.179 → 1.333 ms로 줄었습니다.

내 기기에서 측정 · [Wasm 스칼라](https://multteog.github.io/cupbokki/example-image/?lang=ko&bench=1&variant=scalar) · [Wasm SIMD](https://multteog.github.io/cupbokki/example-image/?lang=ko&bench=1&variant=simd)

새 예제 10개의 측정에는 합성 입력을 사용합니다. FFT는 48 kHz로 샘플링한 두 주파수의 신호를 분석하고, 분류기는 XOR 데이터로 학습합니다. 필터에 불러온 사진은 기기 안에서만 처리합니다.

## 예제로 측정한 성능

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

### 컴파일 시간과 Wasm 크기

`0c4365f`부터 컴파일러가 지역 변수 명령을 합치면서 함수 인라인 비용도 함께 계산합니다. [Go API 벤치마크](tests/examples_benchmark_test.go)에서 예제 25개를 모두 컴파일하고 검증하는 시간은 `1270151`과 비교해 47.605 → 44.932 ms였습니다. 기본 빌드 결과는 총 169,346바이트로 변경 전과 바이트 단위로 같았습니다. Windows x64에서 소스 파일을 메모리에 읽어 둔 뒤 작업자 하나로 전체 빌드 10회의 평균을 구하고, 이를 11번 반복한 중앙값입니다.

```sh
go test ./tests -run '^$' -bench BenchmarkCompileExamples -benchtime 10x -count 11
```

소스에서 빌드한 컴파일러의 `--shrink` 옵션은 비트가 일치하는 `f64` 상수를 짧게 표현하고, 반복문 밖에서 같은 비트열이 반복되는 SIMD 상수를 스칼라 값과 `splat`으로 표현합니다. SIMD 변경 전(`37d8413`)과 비교해 25개 모듈 중 11개가 작아졌고 14개는 바이트 단위로 같았습니다. 전체 크기는 157,965 → 156,835바이트(gzip 레벨 9에서 77,385 → 77,370바이트), 3D 레이 캐스팅은 10,351 → 10,186바이트였습니다. 달라진 25개 작업의 실행 시간 비율은 중앙값 1.000배였습니다(변경 전 ÷ 변경 후, 범위 0.990~1.015배, 예열 50단계, 측정 200단계씩 5회). 기본 옵션에서는 모든 모듈이 동일했습니다.

#### `3b24ea7`의 정수 비교

`x`가 부호 없는 32비트 정수이면 `x > 0` 분기에서 `x`를 직접 검사합니다. 비교 결과를 값으로 쓸 때는 0 또는 1을 반환합니다. `51401bb`와 비교해 기본 빌드 예제 25개 중 15개가 작아졌고 10개는 바이트 단위로 같았습니다. 합계는 170,219 → 169,978바이트(gzip 레벨 9는 78,361 → 78,280바이트), `--shrink`는 160,386 → 160,173바이트였습니다. 변경된 31개 조건의 실행 시간 비율 중앙값은 두 모드 모두 1.000배였습니다.

#### `6fc5aed`의 배열 인덱스 재사용

여러 배열이 같은 인덱스를 사용하면 컴파일러가 바이트 오프셋을 한 번만 계산할 수 있습니다. `da05bc4`와 변경 후 소스에 모두 `--shrink`를 적용해 비교한 결과, 예제 25개 중 13개가 작아졌고 12개는 바이트 단위로 같았습니다.

| 예제 25개 합계 | 변경 전 | 변경 후 |
| --- | ---: | ---: |
| Wasm 크기(바이트) | 163,631 | 162,040 |
| gzip 레벨 9(바이트) | 77,677 | 78,023 |

변경된 예제의 28개 조건에서 실행 시간 비율의 중앙값은 1.000배였습니다. Windows x64, Node.js 26.12.1에서 시드 1로 16단계 예열 후 45단계를 측정하는 과정을 3회 반복했습니다.

### 2D 조명 · BVH 탐색

[2D 레이 캐스터](examples/engine/raycast/hierarchy2.bokki)는 광선 방향에 따라 경계 상자의 진입면과 이탈면을 정합니다. 방향 성분이 음의 0인 경우를 포함해 광선이 상자의 변을 따라갈 때 놓치던 교차점도 찾습니다. `fd76c0b`와 비교해 기본 모듈은 9,503 → 9,463바이트로 줄었습니다. 광선 524,288개를 처리하는 시간은 Wasm 34.416 → 29.257 ms, JS 68.304 → 59.095 ms였습니다(Node.js 26.12.1, 시드 1, 예열 24회 및 측정 80회로 얻은 중앙값 5개의 중앙값).

### 3D 레이 캐스팅 · BVH 구축과 갱신

BVH를 구축할 때 삼각형별 구간 번호를 한 번 계산해 노드를 나눌 때 다시 씁니다. 이때 광선 추적용 삼각형 버퍼를 임시 저장소로 활용합니다. 물체가 움직여도 고정된 삼각형만 있는 하위 트리는 경계 상자를 그대로 유지합니다.

광선 추적 시간은 거의 변하지 않았습니다. 기본 빌드는 36바이트 커졌고 `--shrink` 빌드는 39바이트 작아졌습니다.

| `--shrink` | 변경 전 | 변경 후 |
| --- | ---: | ---: |
| 최초 BVH 구축 · moving-256k | 32.264 ms | 31.358 ms |
| BVH 갱신 · moving-256k | 2.185 ms | 1.400 ms |
| 광선 추적 · moving-4k | 2.510 ms | 2.510 ms |
| 광선 추적 · moving (16k) | 3.220 ms | 3.230 ms |
| 광선 추적 · moving-64k | 3.865 ms | 3.875 ms |
| 한 단계 전체 · moving-256k | 8.068 ms | 7.220 ms |
| Wasm 크기(바이트) | 10,691 | 10,652 |

Windows x64, Node.js 26.12.1에서 `9dd5bac`와 같은 `--shrink` 설정으로 32,400픽셀을 비교했습니다. 최초 구축은 새 인스턴스 11개의 중앙값이고, 프레임 시간은 5회 반복 측정한 결과입니다. 대조한 20,217,600픽셀의 삼각형 ID와 색상이 모두 일치했습니다. [6개 설정별 결과와 재현 방법](docs/raycast-refit.md)

이후 삼각형의 두 변을 BVH에서 다시 읽어 쓰고 한 행의 임시 버퍼를 절반으로 줄였습니다. `f0c5b0e`와 별도로 비교한 `--shrink` 빌드에서 광선 추적 시간은 `moving-256k`에서 5.795 → 5.420 ms, `moving-4k`에서 2.510 → 2.490 ms였습니다. 모듈은 10,635 → 10,351바이트로 줄었습니다. 4k 최초 구축 시간은 편차가 컸습니다(인스턴스 101개 중앙값 0.387 → 0.424 ms).

### Wasm 최적화 측정 결과 · `f47c3e7` → `a4c9528`

`--shrink`는 함수 호출을 본문으로 바꿀 때 예상되는 용량 증가를 제한합니다. `--optimize 2`는 `d[i] *= a` 같은 복합 대입도 벡터화할 수 있습니다. `--safe`와 함께 쓰면 범위를 먼저 확인하고, 조건을 만족하지 않을 때는 원래 순서로 한 원소씩 검사하고 실행합니다.

이전 소스 `f47c3e7`과 `a4c9528`에서 각각 컴파일러와 예제를 빌드해 같은 옵션으로 비교했습니다. `--shrink`는 소스 빌드에서 사용할 수 있으며 `v0.1.0-rc.2` 다운로드에는 포함되지 않습니다.

| 빌드 | 이전 바이트 | 현재 바이트 | 시간 배수 |
| --- | ---: | ---: | ---: |
| 기본 | 172,142 | 171,728 | 1.000× |
| `--shrink` | 164,059 | 163,581 | 1.022× |
| `--optimize 2` | 172,954 | 172,528 | 1.013× |
| `--safe --optimize 2` | 315,570 | 311,842 | 1.005× |

크기는 25개 모듈의 합계입니다. 시간 배수는 43개 조건에서 구한 **이전 시간 ÷ 현재 시간**의 중앙값입니다. 1보다 크면 현재 빌드가 빠릅니다. 기본 빌드에서 18개 예제의 바이너리는 바뀌지 않았습니다.

2D 군집 이동에서는 두 방향의 흔들림 계산에 필요한 값을 공유하고, 3D 레이 캐스팅에서는 그림자 광선의 방향 역수를 한 행에서 재사용합니다. 다음은 예제별 한 단계의 실행 시간입니다.

| 예제와 설정 | 이전 ms | 현재 ms | 시간 배수 |
| --- | ---: | ---: | ---: |
| 2D 군집 이동 · flocking · 기본 | 0.54620 | 0.54770 | 0.997× |
| 2D 군집 이동 · flocking · `--shrink` | 0.61930 | 0.57350 | 1.080× |
| 3D 레이 캐스팅 · still-256k · 기본 | 9.27720 | 9.15070 | 1.014× |
| 3D 레이 캐스팅 · still-256k · `--optimize 2` | 10.64050 | 10.53925 | 1.010× |
| 반응 확산 · 기본 | 0.24735 | 0.16515 | 1.498× |
| 3D 템플릿 · 기본 | 0.02890 | 0.02605 | 1.109× |
| FFT · `--safe --optimize 2` | 0.04100 | 0.03220 | 1.273× |
| 이미지 필터 · scalar · `--optimize 2` | 17.80000 | 14.68950 | 1.212× |
| 이미지 필터 · simd · 기본 | 3.51005 | 2.88755 | 1.216× |

기본 빌드에서 2D 군집의 `crossing-2`는 0.919배, `--shrink`로 빌드한 3D 레이 캐스팅의 `moving-256k`는 0.924배였습니다. 같은 바이너리에서도 시간 차이가 관측돼 개별 측정값은 실행 환경과 순서에 따라 달라질 수 있습니다.

[전체 측정표와 재현 방법](docs/loop-benchmarks.md)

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

유체 예제는 각 하위 단계에서 이웃 입자의 범위를 한 번만 기록합니다. 입자 16,000개로 `3b24ea7`과 별도 비교한 결과, Wasm 한 단계의 실행 시간은 4.140 → 4.034 ms였습니다(5회 평균 시간의 중앙값). 모듈은 90바이트 작아졌고, 이 조건에서 격자 계산용 임시 메모리는 약 213 KiB 늘었습니다.

천 시뮬레이션은 두 종류의 가로 연결에 같은 계산 코드를 쓰고, 사각형 네 개의 늘어난 정도를 동시에 구합니다. 지면에 닿아도 고정한 입자는 제자리에 남습니다. `0213767`과 별도로 비교했을 때 기본 모듈은 9,123 → 8,766바이트로 줄었습니다. 입자 16,384개로 5회 측정한 단계별 실행 시간의 중앙값은 0.961 → 0.920 ms였습니다.

[소프트웨어 래스터라이저](examples/example-rasterizer/scene.bokki)는 삼각형마다 그릴 범위를 한 번만 화면에 맞춰 자르고, 그림자 안에서는 법선 보간과 반사광 계산을 건너뜁니다. `d0885bd`와 비교해 512 × 512에서 프레임당 Wasm 실행 시간은 10.586 → 8.765 ms였습니다(화면 표시 제외, 5회 평균 시간의 중앙값). 기본 모듈은 2,770 → 2,522바이트로 줄었고, gzip 레벨 9로 압축한 크기는 1,315 → 1,395바이트로 늘었습니다.

2D와 3D 길 찾기는 첫 질의 때 통로 양 끝에서 띄울 거리를 비율로 계산해 둡니다. A* 탐색과 경로를 다듬는 단계에서 이 값을 함께 씁니다. `06a2dd4`와 별도로 비교한 결과, 단계당 512개 경로를 찾는 Wasm 실행 시간은 2D에서 10.09 → 9.08 ms, 3D에서 3.52 → 3.08 ms로 줄었습니다. 각 회차의 평균을 구한 뒤 5회 중앙값을 취했습니다. 기본 빌드는 각각 152바이트 커졌고 캐시는 단방향 연결 하나당 8바이트를 씁니다.

물리 예제는 물체가 차지하는 격자 칸의 번호를 바로 사용합니다. 3D에서는 속도를 읽고 쓰는 SIMD 코드를 공통 함수로 묶었습니다. 위와 같은 조건으로 `6fc5aed`와 따로 비교한 5회 측정의 중앙값은 2D 물체 10,000개에서 1.912 → 1.858 ms, 3D 물체 4,000개에서 2.151 → 2.096 ms였습니다. Wasm 크기는 각각 15,271 → 14,709바이트, 21,004 → 19,667바이트로 줄었습니다.

<details>
<summary>측정 재현 방법</summary>

루트에서 예제를 빌드한 뒤 벤치를 실행하거나 [127.0.0.1:8377](http://127.0.0.1:8377/?lang=ko)에서 예제를 열어 보세요. macOS와 Linux에서는 먼저 `export CUPBOKKI="$PWD/cupbokki"`를 실행합니다.

```sh
node examples/tools/build.js
node examples/tools/bench_wasm.js
node examples/tools/serve.js
```

</details>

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

[함수 2,000개 WAT 벤치](internal/wat/benchmark_test.go)에서 조립 **5.04 ms**, 텍스트 출력 **3.30 ms**를 기록했습니다. Go 1.27.5, GOMAXPROCS=32에서 각각 네 번 측정한 중앙값입니다.

[크기 회귀 시험](tests/size_corpus/)의 프로그램 13개를 컴파일한 결과는 총 **30,781바이트**입니다. [WebAssembly 공식 시험 묶음](tests/specification/README.md)에서 선정한 155개 파일의 명령 **54,099건**이 모두 통과했습니다. 이 검사를 재현하려면 Node.js와 안내된 버전의 시험 묶음을 준비합니다.

```sh
go test -count=1 ./...
```

[표준 라이브러리](docs/standard-library.md) · [JavaScript 연동](docs/javascript-host.md) · [C 코드 이식](docs/porting-from-c.md) · [진단 코드](docs/diagnostics.md)

**0.1.0-rc.2 · 정식 출시 전** · [MIT](LICENSE) © 2026 multteog · [외부 코드 고지](THIRD_PARTY_NOTICES.md)
