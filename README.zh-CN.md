<div align="center">

<img src="examples/paper-cup.svg" width="116" height="116" alt="CUPBOKKI">

[English](README.md) &nbsp; · &nbsp; [한국어](README.ko.md) &nbsp; · &nbsp; [日本語](README.ja.md) &nbsp; · &nbsp; **简体中文**

# CUPBOKKI

**用一个可执行文件生成 WebAssembly。**<br>CUPBOKKI 将 **bokki 脚本**或 **WAT** 转换为 `.wasm` 文件。

[下载](#下载) · [在线示例集](https://multteog.github.io/cupbokki/?lang=zh-CN) · [测量结果](#示例运行时间) · [语言规范](docs/language.md) · [命令行和 Go API](docs/command-line.md)

<a href="https://multteog.github.io/cupbokki/example-voxel-ao/index.html?lang=zh-CN"><img src="docs/screenshots/voxel-ao.png" width="31%" alt="体素加速环境光遮蔽"></a>&nbsp; <a href="https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=zh-CN"><img src="docs/screenshots/rasterizer.png" width="31%" alt="CPU 光照与反射"></a>&nbsp; <a href="https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=zh-CN"><img src="docs/screenshots/fluid-2d.png" width="31%" alt="二维流体"></a>

</div>

CUPBOKKI 的目标是让用户无需配置专门的构建环境就能轻松生成 Wasm。提高 Wasm 的运行速度并非主要目标。示例中的倍率比较了 JavaScript 和 WebAssembly 两种实现的运行时间。

## 下载

可执行文件内含标准模块。生成 Wasm 无需安装 Go、C 编译器或 Node.js。下面仅在终端运行 JavaScript 示例时使用 Node.js。

| 系统 | 可执行文件 |
| --- | --- |
| Windows x64 | [cupbokki.exe](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.7/cupbokki.exe) |
| Linux x64 | [cupbokki](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.7/cupbokki) |
| macOS Apple Silicon (ARM64) | [cupbokki-macos-arm64](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.7/cupbokki-macos-arm64) · [SHA-256](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.7/cupbokki-macos-arm64.sha256) |
| macOS Intel | [cupbokki-macos-amd64](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.7/cupbokki-macos-amd64) · [SHA-256](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.7/cupbokki-macos-amd64.sha256) |
| Linux ARM64 | [cupbokki-linux-arm64](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.7/cupbokki-linux-arm64) |

[v0.1.0-rc.7](https://github.com/multteog/cupbokki/releases/tag/v0.1.0-rc.7) · [SHA-256](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.7/SHA256SUMS)

## 第一个 Wasm 模块

将以下代码保存为 `speed.bokki`，与可执行文件放在同一目录。这个函数根据水平和垂直方向的速度分量计算速率。

```bokki
export f32 speed(f32 vx, f32 vy) {
    return f32.sqrt(vx * vx + vy * vy);
}
```

在该目录中运行对应系统的命令，即可生成 `speed.wasm`。本例生成的模块为 **64 字节**，没有导入项。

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
<summary>用 Node.js 验证结果</summary>

将以下代码保存为同一目录下的 `check.mjs`，运行 `node check.mjs`，输出为 `5`。

```js
import { readFileSync } from 'node:fs';
const bytes = readFileSync('speed.wasm');
const instance = new WebAssembly.Instance(new WebAssembly.Module(bytes));
console.log(instance.exports.speed(3, 4));
```

</details>

### 从 JavaScript 调用

在编译命令中加上 `--js` 即可同时生成 `speed.mjs`。将它与 `speed.wasm` 放在同一目录，把以下代码保存为 `run.mjs`。运行 `node run.mjs` 将输出 `5`。

```js
import createSpeed from './speed.mjs';
const math = await createSpeed();
console.log(math.speed(3, 4));
```

如需同时生成类型声明，请使用 `--typescript`。开发时使用 `--watch --debug --js` 可自动重新构建受影响的模块，并查看受支持的 Wasm 陷阱对应的源码位置。 [绑定](docs/javascript-host.md#generated-bindings) · [兼容性](docs/compatibility.md)

## 24 个示例

**[在线示例集 ↗](https://multteog.github.io/cupbokki/?lang=zh-CN)** · 按类别筛选或按名称搜索，点击预览图即可在浏览器中运行。

**[CPU 光照与反射](https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=zh-CN)** · 拖动珊瑚色球体可移动它，拖动背景可旋转视角。将任一效果设为 0 即可关闭。**实时 JS / Wasm** 在独立工作线程中按当前设置各运行 4 次，每个引擎各有两次先运行。面板显示耗时中位数及其比值。≈ 表示最近一次操作前的测量值。关闭实时对比可消除额外的 CPU 负载。

在启用全部四种效果的 256 × 256 场景中，CPU 单步耗时中位数为 JS 10.28 ms、Wasm 9.30 ms。模块大小为 7,974 字节。计算地面反射时，同一扫描线上的像素共享深度范围。两者的差距较小，浏览器和系统负载可能改变快慢顺序。

**[体素加速环境光遮蔽](https://multteog.github.io/cupbokki/example-voxel-ao/index.html?lang=zh-CN)** · 拖动珊瑚色球体，切换环境光遮蔽（AO）、直接光和合成光照。CPU 每步更新 128³ 网格，采样 32、64 或 128 个环境光方向和 16 个光源方向。计时不含初始化和 WebGL2 绘制。

### 如何理解 JS 和 Wasm 的运行时间

**JS ÷ Wasm** 是完成同一任务的一步计算时，JS 耗时与 Wasm 耗时的比值。**2 倍**表示 Wasm 版本只用了 JS 版本一半的时间。**小于 1 倍**表示 JS 版本更快。

这个比值反映了示例中 JavaScript 与 WebAssembly 两种实现的运行时间差异。**它不代表 CUPBOKKI 的编译速度或编译器优化带来的性能提升。** 算法、内存布局、输入规模和运行引擎都会影响结果。

按 **B** 切换实现，点击倍率可在不切换的情况下进行对比。这项快速测试使用所选输入规模和默认场景，不计入绘制和手动编辑的状态。下表为 Node.js 实测数据。

<details>
<summary>示例测量条件与波动</summary>

[示例数据](examples/results.json)来自 Windows x64 · Ryzen AI Max+ 395 · Node.js 26.12.1，覆盖 24 个示例、40 种配置和 120 种输入条件。种子为 1，每轮预热 18 步、计时 30 步，共 5 轮。每步交替执行 JS 和 Wasm，不计绘制。

每轮用 JS 时间中位数除以 Wasm 时间中位数，再取 5 轮倍率的中位数。每行显示默认模式下三种输入规模的倍率范围。可在示例页的**详情**中展开**各轮倍率范围**查看同一输入的波动。120 种条件下，倍率相对极差（最大值与最小值之差除以中位数）的中位数为 2.29%，其中 12 种超过 10%。浏览器 B 键用于单独的快速测试。 每轮开始前的 CPU 使用率均不超过 12%。计入测试本身的负载后，有 15 种配置在至少一轮测量中 CPU 使用率超过了 12%。细微差异可能受负载影响。

</details>

| 预览 | 运行 | 看点 | JS ÷ Wasm（耗时） | 源码 |
| :---: | --- | --- | ---: | :---: |
| <a href="https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=zh-CN"><img src="docs/screenshots/crowd-2d.png" width="144" alt="二维人群寻路"></a> | [▶ 二维人群寻路](https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=zh-CN) | 设置目标，观察人群沿橙色路线移动并相互避让。 | 1.90–1.94× | [bokki](examples/example-crowd-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=zh-CN"><img src="docs/screenshots/fluid-2d.png" width="144" alt="二维流体"></a> | [▶ 二维流体](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=zh-CN) | 16,000 个粒子形成的波浪 | 6.01–6.63× | [bokki](examples/example-fluid-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=zh-CN"><img src="docs/screenshots/physics-2d.png" width="144" alt="二维物理"></a> | [▶ 二维物理](https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=zh-CN) | 10,000 个刚体的碰撞 | 2.54–2.71× | [bokki](examples/example-physics-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=zh-CN"><img src="docs/screenshots/raycasting-2d.png" width="144" alt="二维光影"></a> | [▶ 二维光影](https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=zh-CN) | 65,536 条射线勾勒阴影边缘 | 2.48–2.55× | [bokki](examples/example-raycasting-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-hills-3d/index.html?lang=zh-CN"><img src="docs/screenshots/hills-3d.png" width="144" alt="三维山地寻路"></a> | [▶ 三维山地寻路](https://multteog.github.io/cupbokki/example-hills-3d/index.html?lang=zh-CN) | 行人沿山路行走，鸟群在路线的上方飞翔。 | 1.76–1.82× | [bokki](examples/example-hills-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=zh-CN"><img src="docs/screenshots/cloth-3d.png" width="144" alt="三维布料"></a> | [▶ 三维布料](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=zh-CN) | 风力、张力与球体碰撞 | 5.48–5.60× | [bokki](examples/example-cloth-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=zh-CN"><img src="docs/screenshots/physics-3d.png" width="144" alt="三维物理"></a> | [▶ 三维物理](https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=zh-CN) | 4,000 个球体和箱子的掉落与堆叠 | 1.98–2.22× | [bokki](examples/example-physics-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=zh-CN"><img src="docs/screenshots/raycasting-3d.png" width="144" alt="三维光线追踪"></a> | [▶ 三维光线追踪](https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=zh-CN) | 用 CPU 追踪运动物体及其阴影 | 3.73–4.36× | [bokki](examples/example-raycasting-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-culling/index.html?lang=zh-CN"><img src="docs/screenshots/culling.png" width="144" alt="城市剔除"></a> | [▶ 城市剔除](https://multteog.github.io/cupbokki/example-culling/index.html?lang=zh-CN) | 调整视野角度，在小地图上查看建筑的可见性 | 1.09–1.11× | [bokki](examples/example-culling/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=zh-CN"><img src="docs/screenshots/pathtracing.png" width="144" alt="光线与路径追踪"></a> | [▶ 光线与路径追踪](https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=zh-CN) | 拖动球体或光源查看反射，松开后观察间接光逐渐收敛。 | 3.25–3.29× | [bokki](examples/example-pathtracing/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-sdfgi/index.html?lang=zh-CN"><img src="docs/screenshots/sdfgi.png" width="144" alt="SDFGI · 距离场"></a> | [▶ SDFGI · 距离场](https://multteog.github.io/cupbokki/example-sdfgi/index.html?lang=zh-CN) | 根据到表面的距离调整光线步长 | 1.87–2.09× | [bokki](examples/example-sdfgi/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-voxel-ao/index.html?lang=zh-CN"><img src="docs/screenshots/voxel-ao.png" width="144" alt="体素加速环境光遮蔽"></a> | [▶ 体素加速环境光遮蔽](https://multteog.github.io/cupbokki/example-voxel-ao/index.html?lang=zh-CN) | 移动球体，观察接触处的明暗变化和柔和阴影 | 1.32–1.40× | [bokki](examples/example-voxel-ao/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=zh-CN"><img src="docs/screenshots/mesh-voxels.png" width="144" alt="动态网格体素化"></a> | [▶ 动态网格体素化](https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=zh-CN) | 移动网格，观察 128³ 网格的体素切片 | 1.58–1.87× | [bokki](examples/example-mesh-voxels/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=zh-CN"><img src="docs/screenshots/rasterizer.png" width="144" alt="CPU 光照与反射"></a> | [▶ CPU 光照与反射](https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=zh-CN) | 体积雾、镜面多次反射、地面屏幕空间反射（SSR）和蜡球的次表面散射 | 1.08–1.10× | [bokki](examples/example-rasterizer/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=zh-CN"><img src="docs/screenshots/terrain-3d.png" width="144" alt="三维地形"></a> | [▶ 三维地形](https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=zh-CN) | 用分形噪声生成平滑地形 | 2.60–2.78× | [bokki](examples/example-terrain-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-voxels/index.html?lang=zh-CN"><img src="docs/screenshots/voxels.png" width="144" alt="体素地形"></a> | [▶ 体素地形](https://multteog.github.io/cupbokki/example-voxels/index.html?lang=zh-CN) | 改变地形高度并提取外露面 | 1.41–1.43× | [bokki](examples/example-voxels/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-smoke/index.html?lang=zh-CN"><img src="docs/screenshots/smoke.png" width="144" alt="三维流体 · 烟雾"></a> | [▶ 三维流体 · 烟雾](https://multteog.github.io/cupbokki/example-smoke/index.html?lang=zh-CN) | 在压力投影后的三维速度场中拖动烟源 | 1.79–1.99× | [bokki](examples/example-smoke/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-image/index.html?lang=zh-CN"><img src="docs/screenshots/image.png" width="144" alt="图像滤镜"></a> | [▶ 图像滤镜](https://multteog.github.io/cupbokki/example-image/index.html?lang=zh-CN) | 拖入照片并拖动对比 3×3 滤镜效果 | 2.55–2.57× | [bokki](examples/example-image/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fractal/index.html?lang=zh-CN"><img src="docs/screenshots/fractal.png" width="144" alt="曼德勃罗与朱利亚"></a> | [▶ 曼德勃罗与朱利亚](https://multteog.github.io/cupbokki/example-fractal/index.html?lang=zh-CN) | 拖动和缩放探索逃逸时间分形 | 1.01–1.04× | [bokki](examples/example-fractal/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-reaction/index.html?lang=zh-CN"><img src="docs/screenshots/reaction.png" width="144" alt="反应扩散"></a> | [▶ 反应扩散](https://multteog.github.io/cupbokki/example-reaction/index.html?lang=zh-CN) | 绘制反应区域并调节供给和衰减速率 | 1.66–1.75× | [bokki](examples/example-reaction/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-neural/index.html?lang=zh-CN"><img src="docs/screenshots/neural.png" width="144" alt="神经网络分类器"></a> | [▶ 神经网络分类器](https://multteog.github.io/cupbokki/example-neural/index.html?lang=zh-CN) | 添加带标签的点并观察决策边界的变化 | 1.23–1.23× | [bokki](examples/example-neural/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fft/index.html?lang=zh-CN"><img src="docs/screenshots/fft.png" width="144" alt="音频频谱 · FFT"></a> | [▶ 音频频谱 · FFT](https://multteog.github.io/cupbokki/example-fft/index.html?lang=zh-CN) | 调节信号频率并观察基 2 FFT 峰值 | 2.08–2.71× | [bokki](examples/example-fft/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-compression/index.html?lang=zh-CN"><img src="docs/screenshots/compression.png" width="144" alt="字节压缩"></a> | [▶ 字节压缩](https://multteog.github.io/cupbokki/example-compression/index.html?lang=zh-CN) | 改变输入模式并比较游程编码与 LZ 引用 | 1.36–1.38× | [bokki](examples/example-compression/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-sorting/index.html?lang=zh-CN"><img src="docs/screenshots/sorting.png" width="144" alt="整数排序"></a> | [▶ 整数排序](https://multteog.github.io/cupbokki/example-sorting/index.html?lang=zh-CN) | 改变输入分布并比较基数排序和归并排序 | 1.13–1.52× | [bokki](examples/example-sorting/scene.bokki) |

### 场景操作

- **光线与路径追踪** · 拖动球体或光源查看反射，松开后观察间接光逐渐收敛。 拖动背景旋转视角，按住 Shift 拖动平移，滚轮缩放。
- 在**城市剔除**中，左右拖动旋转视角，上下拖动前进或后退。小地图标出视野以及显示、被遮挡和视野外的建筑。可分别切换视锥、遮挡和背面剔除。
- 在 **SDFGI** 中可拖动光源或方块。移动方块时重建距离场，更新阴影和一次反射的间接光。

## 示例运行时间

[编译时间和输出大小](#编译时间和输出大小) · [安全检查和优化选项](#安全检查和优化选项)

网格与图像示例使用手写 SIMD 代码。**标量 ÷ SIMD** 比较相同设置下两种 Wasm 实现的运行时间，无法据此判断编译器自动向量化的效果。

### [▶ 动态网格体素化](https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=zh-CN)

拖动网格、调节切片，点击**比较三种方式**。三种方式都在 128³ 网格中先标记顶点所在单元，跳过已覆盖范围，最后统计置位数。SIMD 每次变换四个三角形，并在 YZ、ZX 和 XY 平面上并行计算相同的相交表达式。

| 三角形数量 | JS | Wasm | Wasm SIMD |
| ---: | ---: | ---: | ---: |
| 32,768 | 4.720 / 0.25 | 2.555 / 0.46 | 2.335 / 0.51 |
| 65,536 | 5.115 / 0.46 | 2.701 / 0.87 | 2.346 / 1.01 |
| 131,072 | 6.599 / 0.72 | 3.596 / 1.31 | 2.913 / 1.62 |
| 262,144 | 8.251 / 1.14 | 4.954 / 1.90 | 3.444 / 2.74 |
| 524,288 | 12.352 / 1.53 | 7.812 / 2.42 | 4.809 / 3.92 |

普通 Wasm 耗时除以 SIMD 耗时为 **1.09–1.63×**。上表比较 JS 和普通 Wasm。 两种实现共用一个 5,015 字节的模块。SIMD 仅提取需要扫描网格的三角形坐标。

每格为**时间 (ms) / 有效输入吞吐量 (GB/s)**。只计算每个三角形 36 字节的输入，不计工作缓冲区访问，也不测量物理 RAM 带宽。[测试程序](examples/tools/mesh-voxels.js)轮换全部 6 种执行顺序，逐步核对占用网格。每轮预热 30 步、计时 60 步，取 5 轮中位数的中位数，不含网格生成和绘制。[数据](docs/mesh-voxels.json)

在 524,288 个三角形下，SIMD 各轮时间中位数为 4.771–4.950 ms，同轮普通 Wasm ÷ SIMD 为 1.61–1.63×。

### RGBA 测试图案的高斯模糊

单位为每帧毫秒。

| 分辨率 | JS | Wasm 标量 | Wasm SIMD | 标量 ÷ SIMD |
| --- | ---: | ---: | ---: | ---: |
| 1280 × 720 | 22.177 | 6.039 | 1.595 | 3.76× |
| 1920 × 1080 | 34.820 | 13.562 | 3.567 | 3.81× |
| 3840 × 2160 | 130.987 | 51.717 | 13.587 | 3.86× |

[三引擎测试](docs/image-benchmark.json)采用默认构建，不计绘制。每轮预热 18 帧，测量 30 帧，共 5 轮。分别取各轮时间中位数和配对倍率的中位数。

在此设备上测量 · [Wasm 标量](https://multteog.github.io/cupbokki/example-image/?lang=zh-CN&bench=1&variant=scalar) · [Wasm SIMD](https://multteog.github.io/cupbokki/example-image/?lang=zh-CN&bench=1&variant=simd)

### 在 SDFGI 中移动物体

上方示例表中的倍率在物体静止时测得。单独的[移动基准测试](examples/tools/lighting-motion.js)包括移动方块、重建体素数据以及更新可见性和光照。Wasm 耗时包含共用的 JS 场景处理。[Node.js 数据](docs/lighting-motion.json)每轮预热 50 步、计时 200 步，取 5 轮中位数的中位数。最后一列为 [Chromium](tests/browser/lighting.mjs) 单独预热 15 帧后测量 60 帧的中位数，包括 960×540 绘制和像素回读。

| GI | Wasm 计算 | JS 计算 | Chromium 帧时间 |
| --- | ---: | ---: | ---: |
| SDFGI | 1.819 ms | 1.856 ms | 6.90 ms |

### 默认设置下 Wasm 的单步运行时间

| 示例 | 每步工作量 | Wasm 大小（字节） | 中位数 | 第 95 百分位数 |
| --- | ---: | ---: | ---: | ---: |
| [二维流体](examples/example-fluid-2d/scene.bokki) | 16,000 个粒子 | 6,528 | 4.270 ms | 4.567 ms |
| [三维布料](examples/example-cloth-3d/scene.bokki) | 16,384 个粒子 | 8,762 | 1.024 ms | 1.113 ms |
| [三维物理](examples/example-physics-3d/scene.bokki) | 4,000 个刚体 | 19,432 | 2.242 ms | 3.183 ms |
| [二维人群寻路](examples/example-crowd-2d/scene.bokki) | 20,000 个智能体 | 17,376 | 5.480 ms | 7.562 ms |

种子为 1，每轮预热 50 步、计时 200 步，共 5 轮。每列取各轮对应统计量的中位数，不含初始化和绘制。[数据](docs/benchmarks.json)

<details>
<summary>连续运行与内存使用</summary>

对人群移动、物理和射线投射的 18 种模式[分别测试了 600 步](tests/quality/game-stability.mjs)，级别 1 和 2 在全部 198 个检查点的结果一致。人群移动和山地寻路的 6 种模式从级别 1 保存的状态切换到级别 2 继续运行，结果也一致。Wasm 线性内存保持初始大小。使用中等规模输入和种子 37，排除绘制时间后，级别 2 有 4 种模式的单步 CPU 耗时第 95 百分位数超过 16.67 ms。

</details>

<details>
<summary>复测示例运行时间</summary>

在仓库根目录构建示例后，可运行基准测试，或启动服务并访问 [127.0.0.1:8377](http://127.0.0.1:8377/?lang=zh-CN)。使用 macOS 或 Linux 时，请先执行 `export CUPBOKKI="$PWD/cupbokki"`。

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

## 编译时间和输出大小

下表列出编译并验证全部 24 个示例所需的时间和生成的文件大小，不含示例运行时间。

| 设置 | 编译与验证 | Wasm 字节数 | gzip 字节数 |
| --- | ---: | ---: | ---: |
| 示例默认配置 | 21.47 ms | 150,315 | 69,871 |
| 级别 2 | 28.62 ms | 147,814 | 70,743 |
| 级别 2 + PGO | 28.96 ms | 147,797 | 71,002 |

测量环境为 Windows x64 · Ryzen AI Max+ 395，使用单个工作线程并将源码缓存在内存中。每轮完整构建 12 次，取 10 轮平均耗时的中位数。大小为 24 个模块的总和，最后一列为逐个文件使用 gzip 级别 9 压缩后的总和。PGO 使用每个模式的最小输入和种子 2 训练 12 步，计时不含训练和读取剖面文件。运行时间和文件大小需分别测量。 除 PGO 构建外，光照示例均使用 `--shrink`。

表中的时间来自同一进程内的重复构建。单次运行 CLI 还需要进程启动和文件读写时间。 [编译时间测量方法](docs/loop-benchmarks.md)

## 安全检查和优化选项

运行 `cupbokki --version` 可查看版本。以下命令适用于 **v0.1.0-rc.7**。

`--safe` 在运行时检查数组和切片越界、空指针访问以及索引计算中的地址溢出。检查失败时会触发陷阱。原始指针不含长度信息。请在宿主端验证外部缓冲区的长度，并以切片传递。

```sh
cupbokki speed.bokki --safe --validate
cupbokki examples/example-compression/scene.bokki --optimize 2 --opt-report --validate > loops.jsonl
```

<details>
<summary>级别 2 和基于性能分析的优化</summary>

默认为级别 1。级别 2 跨分支跟踪值的定义（SSA），检查内存访问范围是否重叠，并复用循环中的索引计算。除数组循环外，还能将多条相互独立的标量运算组合为向量运算（SLP）。包含 SIMD 指令的模块需要运行环境支持。

[级别 2 的循环优化](docs/loop-benchmarks.md#inner-loops-branches-and-indexed-reads)支持条件写入、间接读取和最多四个输出数组。累加时，编译器可以并行计算相互独立的项，再按原始顺序相加。循环较短、缓冲区重叠或存在数据依赖时，可能采用标量处理。

**数据驱动的处理**可以将表和按属性分组的数组放在线性内存中，由 JavaScript 传入偏移量、数量和配置参数，批量处理数据。[FFT](examples/example-fft/scene.bokki) 连续存放系数并采用级别 2。[3D 烟雾](examples/example-smoke/scene.bokki) 逐行遍历内部单元，保留压力更新顺序。[内存布局和宿主集成](docs/data-oriented.md)

级别 2 可在 SIMD 寄存器中按字段重排结构体数据（SoA），将两个独立的更新操作分成两个循环，并调整矩阵遍历顺序。宿主可见的内存布局保持不变。`--opt-report` 分别使用 `soa`、`distributed` 和 `interchanged` 标记这些优化。[适用条件和专项测试](docs/loop-benchmarks.md#layout-and-iteration-order)

`loops.jsonl` 记录每个循环的优化判断。SLP 和手写 SIMD 不计入循环自动向量化次数。使用[基于运行数据的优化](docs/profile.md)时，先运行通过 `--profile-generate` 构建的模块，再用 `--profile-use counts.json` 重新构建。编译器根据函数调用次数和循环头执行次数决定内联和分支布局。发布模块不含计数器。 [优化详情](docs/loop-benchmarks.md)

</details>

## 语言和工具特性

- **bokki 脚本。** 支持枚举、`switch`、`for` 和按字段顺序初始化结构体。数值类型转换须显式指定。
- **SIMD 和内存管理。** 支持 128 位向量运算。可以使用 `heap` 批量释放内存，也可以使用 `allocator` 逐块释放。标准模块内置于可执行文件中。
- **两种输入格式。** 可以直接汇编 `.wat` 文件，也可以查看 bokki 生成的指令。用 `--jobs` 改变并行度后，输出仍逐字节一致。
- **开发工具。** [精简参考手册](docs/reference.txt)汇总了语法和 API。`./cupbokki speed.bokki --check --diagnostics json` 将 JSON 诊断信息写入标准错误流，不生成文件。

<details>
<summary>从源码构建</summary>

要复现示例，请使用 Go 1.27 或以上版本构建 `v0.1.0-rc.7`。

[CI](.github/workflows/verify.yml) 在 Linux 和 Windows 上使用 `CGO_ENABLED=0` 进行测试。[macOS 测试](.github/workflows/macos.yml)单独运行，只有在目标架构上通过验证的文件才会加入[发布页](https://github.com/multteog/cupbokki/releases/tag/v0.1.0-rc.7)。

```sh
go build ./command/cupbokki
```

如需用 Go 安装预发布版本，请运行以下命令。

```sh
go install github.com/multteog/cupbokki/command/cupbokki@v0.1.0-rc.7
```

</details>

## 测试与参考资料

[体积回归测试](tests/size_corpus/)中 13 个程序的编译产物共 **30,673 字节**。[WebAssembly 官方测试套件](tests/specification/README.md)中选取的 155 个文件共 **54,099 条命令**，全部通过。复现测试需要安装 Node.js 并获取指定版本的测试套件。

[示例验证](tests/quality/examples.mjs)使用两种输入规模分别运行 40 项工作负载，比较导出的状态、绘制元素数量和输出缓冲区。检查范围包括未保存在状态中的地形网格和射线命中的三角形 ID。

```sh
go test -count=1 ./...
```

[标准库](docs/standard-library.md) · [JavaScript 集成](docs/javascript-host.md) · [从 C 移植](docs/porting-from-c.md) · [诊断代码](docs/diagnostics.md)

**0.1.0-rc.7 · 预发布版** · [MIT](LICENSE) © 2026 multteog · [第三方声明](THIRD_PARTY_NOTICES.md) · [全部项目](https://multteog.github.io/?lang=zh-CN) · [网站仓库](https://github.com/multteog/multteog.github.io)
