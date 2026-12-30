<div align="center">

<img src="examples/paper-cup.svg" width="116" height="116" alt="CUPBOKKI">

[English](README.md) &nbsp; · &nbsp; [한국어](README.ko.md) &nbsp; · &nbsp; [日本語](README.ja.md) &nbsp; · &nbsp; **简体中文**

# CUPBOKKI

开发 CUPBOKKI 的初衷是把 Web 应用中的计算部分单独编译为 WebAssembly。<br>一个可执行文件即可将 **bokki script** 或 **WAT** 转换为 `.wasm` 文件。

[下载](#下载) · [23 个示例](https://multteog.github.io/cupbokki/?lang=zh-CN) · [实测数据](#示例实测数据) · [语言规范](docs/language.md) · [命令行和 Go API](docs/command-line.md)

</div>

## 下载

可执行文件内含标准模块。生成 Wasm 无需安装 Go、C 编译器或 Node.js。

| 系统 | 可执行文件 |
| --- | --- |
| Windows x64 | [cupbokki.exe](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.2/cupbokki.exe) |
| Linux x64 | [cupbokki](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.2/cupbokki) |

各架构通过真机验证后，macOS 下载链接和校验值将自动添加到此表。

[v0.1.0-rc.2](https://github.com/multteog/cupbokki/releases/tag/v0.1.0-rc.2) · [SHA-256](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.2/SHA256SUMS)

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

<details>
<summary>用 Node.js 验证结果</summary>

将以下代码保存为同一目录下的 `speed.mjs`，运行 `node speed.mjs`，输出为 `5`。

```js
import { readFileSync } from 'node:fs';
const bytes = readFileSync('speed.wasm');
const instance = new WebAssembly.Instance(new WebAssembly.Module(bytes));
console.log(instance.exports.speed(3, 4));
```

</details>

## 23 个示例

| 二维流体 · 16,000 个粒子 | 三维布料 · 16,384 个粒子 |
| :---: | :---: |
| [![二维流体 · 16,000 个粒子](docs/screenshots/fluid-2d.png)](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=zh-CN) | [![三维布料 · 16,384 个粒子](docs/screenshots/cloth-3d.png)](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=zh-CN) |

流体模拟的 Wasm 模块只有 **6,568 字节**，布料模拟的模块为 **8,766 字节**。模块将计算结果写入线性内存，WebGL2 渲染器通过类型化数组读取这些数据。这里的大小只计算模拟模块。

**[打开在线示例列表](https://multteog.github.io/cupbokki/?lang=zh-CN)** · 点击预览图或标题，即可在支持 WebGL2 的浏览器中运行，无需安装。

按 **B** 切换引擎并比较单步耗时。点击速度比按钮即可在不切换引擎的情况下测量，暂停时也可使用。工作线程以相同配置和种子初始化两个引擎，不计绘制和运行时手动编辑的状态。**JS ÷ Wasm** 大于 1 表示 Wasm 耗时更短。

[列表中的倍率](examples/results.json)为预热 50 步、测量 200 步后 JS 与 Wasm 用时中位数之比。范围覆盖各输入规模，不含绘制。

| 预览 | 运行 | 看点 | JS ÷ Wasm | 源码 |
| :---: | --- | --- | ---: | :---: |
| <a href="https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=zh-CN"><img src="docs/screenshots/crowd-2d.png" width="144" alt="二维人群寻路"></a> | [▶ 二维人群寻路](https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=zh-CN) | 设置目标，观察人群沿橙色路线移动并相互避让。 | 1.86–2.09× | [bokki](examples/example-crowd-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=zh-CN"><img src="docs/screenshots/fluid-2d.png" width="144" alt="二维流体"></a> | [▶ 二维流体](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=zh-CN) | 16,000 个粒子形成的波浪 | 7.25–7.53× | [bokki](examples/example-fluid-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=zh-CN"><img src="docs/screenshots/physics-2d.png" width="144" alt="二维物理"></a> | [▶ 二维物理](https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=zh-CN) | 10,000 个刚体的碰撞 | 2.75–2.88× | [bokki](examples/example-physics-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=zh-CN"><img src="docs/screenshots/raycasting-2d.png" width="144" alt="二维光影"></a> | [▶ 二维光影](https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=zh-CN) | 65,536 条射线勾勒阴影边缘 | 2.60–2.65× | [bokki](examples/example-raycasting-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-hills-3d/index.html?lang=zh-CN"><img src="docs/screenshots/hills-3d.png" width="144" alt="三维山地寻路"></a> | [▶ 三维山地寻路](https://multteog.github.io/cupbokki/example-hills-3d/index.html?lang=zh-CN) | 行人沿山路行走，鸟群在路线的上方飞翔。 | 1.69–1.87× | [bokki](examples/example-hills-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=zh-CN"><img src="docs/screenshots/cloth-3d.png" width="144" alt="三维布料"></a> | [▶ 三维布料](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=zh-CN) | 风力、张力与球体碰撞 | 5.09–5.38× | [bokki](examples/example-cloth-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=zh-CN"><img src="docs/screenshots/physics-3d.png" width="144" alt="三维物理"></a> | [▶ 三维物理](https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=zh-CN) | 4,000 个球体和箱子的掉落与堆叠 | 2.92–3.36× | [bokki](examples/example-physics-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=zh-CN"><img src="docs/screenshots/raycasting-3d.png" width="144" alt="三维光线追踪"></a> | [▶ 三维光线追踪](https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=zh-CN) | 用 CPU 追踪运动物体及其阴影 | 2.11–3.20× | [bokki](examples/example-raycasting-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-culling/index.html?lang=zh-CN"><img src="docs/screenshots/culling.png" width="144" alt="城市剔除"></a> | [▶ 城市剔除](https://multteog.github.io/cupbokki/example-culling/index.html?lang=zh-CN) | 调整视野角度，在小地图上查看建筑的可见性 | 1.10–4.23× | [bokki](examples/example-culling/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=zh-CN"><img src="docs/screenshots/pathtracing.png" width="144" alt="光线与路径追踪"></a> | [▶ 光线与路径追踪](https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=zh-CN) | 拖动球体或光源查看反射，松开后观察间接光逐渐收敛。 | 2.35–2.60× | [bokki](examples/example-pathtracing/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-sdfgi/index.html?lang=zh-CN"><img src="docs/screenshots/sdfgi.png" width="144" alt="SDFGI · 距离场"></a> | [▶ SDFGI · 距离场](https://multteog.github.io/cupbokki/example-sdfgi/index.html?lang=zh-CN) | 根据到表面的距离调整光线步长 | 1.84–2.42× | [bokki](examples/example-sdfgi/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=zh-CN"><img src="docs/screenshots/mesh-voxels.png" width="144" alt="动态网格体素化"></a> | [▶ 动态网格体素化](https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=zh-CN) | 移动网格，观察 128³ 网格的体素切片 | 1.59–1.90× | [bokki](examples/example-mesh-voxels/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=zh-CN"><img src="docs/screenshots/rasterizer.png" width="144" alt="软件光栅化"></a> | [▶ 软件光栅化](https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=zh-CN) | 拖动旋转带纹理和 CPU 阴影贴图的网格 | 1.01–1.16× | [bokki](examples/example-rasterizer/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=zh-CN"><img src="docs/screenshots/terrain-3d.png" width="144" alt="三维地形"></a> | [▶ 三维地形](https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=zh-CN) | 用分形噪声生成平滑地形 | 2.49–2.58× | [bokki](examples/example-terrain-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-voxels/index.html?lang=zh-CN"><img src="docs/screenshots/voxels.png" width="144" alt="体素地形"></a> | [▶ 体素地形](https://multteog.github.io/cupbokki/example-voxels/index.html?lang=zh-CN) | 改变地形高度并提取外露面 | 1.20–1.24× | [bokki](examples/example-voxels/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-smoke/index.html?lang=zh-CN"><img src="docs/screenshots/smoke.png" width="144" alt="三维流体 · 烟雾"></a> | [▶ 三维流体 · 烟雾](https://multteog.github.io/cupbokki/example-smoke/index.html?lang=zh-CN) | 在压力投影后的三维速度场中拖动烟源 | 1.29–1.36× | [bokki](examples/example-smoke/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-image/index.html?lang=zh-CN"><img src="docs/screenshots/image.png" width="144" alt="图像滤镜"></a> | [▶ 图像滤镜](https://multteog.github.io/cupbokki/example-image/index.html?lang=zh-CN) | 拖入照片并拖动对比 3×3 滤镜效果 | 2.11–2.48× | [bokki](examples/example-image/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fractal/index.html?lang=zh-CN"><img src="docs/screenshots/fractal.png" width="144" alt="曼德勃罗与朱利亚"></a> | [▶ 曼德勃罗与朱利亚](https://multteog.github.io/cupbokki/example-fractal/index.html?lang=zh-CN) | 拖动和缩放探索逃逸时间分形 | 1.03–1.13× | [bokki](examples/example-fractal/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-reaction/index.html?lang=zh-CN"><img src="docs/screenshots/reaction.png" width="144" alt="反应扩散"></a> | [▶ 反应扩散](https://multteog.github.io/cupbokki/example-reaction/index.html?lang=zh-CN) | 绘制反应区域并调节供给和衰减速率 | 1.27–1.32× | [bokki](examples/example-reaction/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-neural/index.html?lang=zh-CN"><img src="docs/screenshots/neural.png" width="144" alt="神经网络分类器"></a> | [▶ 神经网络分类器](https://multteog.github.io/cupbokki/example-neural/index.html?lang=zh-CN) | 添加带标签的点并观察决策边界的变化 | 1.19–1.82× | [bokki](examples/example-neural/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fft/index.html?lang=zh-CN"><img src="docs/screenshots/fft.png" width="144" alt="音频频谱 · FFT"></a> | [▶ 音频频谱 · FFT](https://multteog.github.io/cupbokki/example-fft/index.html?lang=zh-CN) | 调节信号频率并观察基 2 FFT 峰值 | 1.30–1.61× | [bokki](examples/example-fft/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-compression/index.html?lang=zh-CN"><img src="docs/screenshots/compression.png" width="144" alt="字节压缩"></a> | [▶ 字节压缩](https://multteog.github.io/cupbokki/example-compression/index.html?lang=zh-CN) | 改变输入模式并比较游程编码与 LZ 引用 | 1.04–1.07× | [bokki](examples/example-compression/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-sorting/index.html?lang=zh-CN"><img src="docs/screenshots/sorting.png" width="144" alt="整数排序"></a> | [▶ 整数排序](https://multteog.github.io/cupbokki/example-sorting/index.html?lang=zh-CN) | 改变输入分布并比较基数排序和归并排序 | 1.51–1.71× | [bokki](examples/example-sorting/scene.bokki) |

## 示例实测数据

### [▶ 动态网格体素化](https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=zh-CN)

拖动网格、调节切片，点击**比较三种方式**。三种方式都在 128³ 网格中先标记顶点所在单元，跳过已覆盖范围，最后统计置位数。SIMD 每次变换四个三角形，并在 YZ、ZX 和 XY 平面上并行计算相同的相交表达式。

| 三角形数量 | JS | Wasm | Wasm SIMD |
| ---: | ---: | ---: | ---: |
| 32,768 | 7.550 / 0.16 | 4.045 / 0.29 | 3.687 / 0.32 |
| 65,536 | 8.129 / 0.29 | 4.234 / 0.56 | 3.646 / 0.65 |
| 131,072 | 10.382 / 0.45 | 5.603 / 0.84 | 4.500 / 1.05 |
| 262,144 | 13.134 / 0.72 | 7.783 / 1.21 | 5.339 / 1.77 |
| 524,288 | 18.942 / 1.00 | 12.024 / 1.57 | 7.342 / 2.57 |

普通 Wasm 耗时除以 SIMD 耗时为 **1.10–1.64×**。上表比较 JS 和普通 Wasm。 两种实现共用一个 5,025 字节的模块。SIMD 仅提取需要扫描网格的三角形坐标。

每格显示**时间 (ms) / 有效输入吞吐量 (GB/s)**。按每个三角形 36 字节除以总计算时间，不计工作缓冲区访问，与物理 RAM 带宽有区别。[测试程序](examples/tools/mesh-voxels.js)轮换执行顺序并逐步校验占用网格。预热 12 步后测量 50 步取中位数，不含网格生成和绘制。 Windows x64 · Ryzen AI Max+ 395 · Node.js 26.12.1 · [测量数据](docs/mesh-voxels.json) 测量时将 Node 进程固定在逻辑 CPU 2 上。

拖动球体或光源查看反射，松开后观察间接光逐渐收敛。 拖动背景旋转视角，按住 Shift 拖动平移，滚轮缩放。
在**城市剔除**中，左右拖动旋转视角，上下拖动前进或后退。小地图标出视野以及显示、被遮挡和视野外的建筑。可分别切换视锥、遮挡和背面剔除。

在 **SDFGI** 中可拖动光源或方块。移动方块时重建距离场，更新阴影和一次反射的间接光。

**移动方块的性能 · GI 分辨率 32**

上方示例表中的倍率在物体静止时测得。单独的[移动基准测试](examples/tools/lighting-motion.js)包括移动方块、重建体素数据以及更新可见性和光照。Wasm 耗时包含共用的 JS 场景处理。Node.js 预热 50 次后测量 200 次，取中位数。最后一列为 [Chromium](tests/browser/lighting.mjs) 单独预热 15 帧后测量 60 帧的中位数，包括 960×540 绘制和像素回读。

| GI | Wasm 计算 | JS 计算 | Chromium 帧时间 |
| --- | ---: | ---: | ---: |
| SDFGI | 2.207 ms | 2.252 ms | 7.5 ms |

### RGBA 测试图案的高斯模糊

单位为每帧毫秒。

| 分辨率 | JS | Wasm 标量 | Wasm SIMD | 标量 ÷ SIMD |
| --- | ---: | ---: | ---: | ---: |
| 1280 × 720 | 14.171 | 5.548 | 1.151 | 4.82× |
| 1920 × 1080 | 46.164 | 12.544 | 3.279 | 3.83× |
| 3840 × 2160 | 185.033 | 50.385 | 13.342 | 3.78× |

在 Windows x64 和 Node.js 26.12.1 上使用默认构建，不计屏幕显示时间。每轮预热 12 帧并计时 25 帧，取 5 轮耗时中位数的中位数。单独测试的 Sobel 滤镜跳过了模糊计算，720p 下 SIMD 耗时从 3.179 降至 1.333 ms。

在此设备上测量 · [Wasm 标量](https://multteog.github.io/cupbokki/example-image/?lang=zh-CN&bench=1&variant=scalar) · [Wasm SIMD](https://multteog.github.io/cupbokki/example-image/?lang=zh-CN&bench=1&variant=simd)

### 默认构建的运行时间

| 三维物理 · 4,000 个刚体 | 二维人群寻路 · 20,000 个智能体 |
| :---: | :---: |
| [![三维物理 · 4,000 个刚体](docs/screenshots/physics-3d.png)](https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=zh-CN) | [![二维人群寻路](docs/screenshots/crowd-2d.png)](https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=zh-CN) |

| 示例 | 每步工作量 | Wasm 大小（字节） | 中位数 | 第 95 百分位数 |
| --- | ---: | ---: | ---: | ---: |
| [二维流体](examples/example-fluid-2d/scene.bokki) | 16,000 个粒子 | 6,568 | 4.275 ms | 4.620 ms |
| [三维布料](examples/example-cloth-3d/scene.bokki) | 16,384 个粒子 | 8,766 | 0.983 ms | 1.342 ms |
| [三维物理](examples/example-physics-3d/scene.bokki) | 4,000 个刚体 | 19,664 | 2.466 ms | 2.977 ms |
| [二维人群寻路](examples/example-crowd-2d/scene.bokki) | 20,000 个智能体 | 17,317 | 5.287 ms | 6.245 ms |

本次测量使用 AMD Ryzen AI Max+ 395、Windows x64 和 Node.js 26.12.1。随机种子为 1，预热 50 步后测量 200 步。表中时间为单步模拟耗时，不含初始化和渲染。实际结果因运行环境而异。[原始数据](docs/benchmarks.json)

<details>
<summary>复现测量结果</summary>

在仓库根目录构建示例后，可运行基准测试，或启动服务并访问 [127.0.0.1:8377](http://127.0.0.1:8377/?lang=zh-CN)。使用 macOS 或 Linux 时，请先执行 `export CUPBOKKI="$PWD/cupbokki"`。

```sh
node examples/tools/build.js
node examples/tools/bench_wasm.js
node examples/tools/serve.js
```

</details>

### 部署前检查

下载版 `v0.1.0-rc.2` 支持 `--safe`、`--opt-report` 和实验性的 `--optimize 2`。运行 `cupbokki --version` 可查看当前版本。

`--safe` 在运行时检查数组和切片越界、空指针访问以及索引计算中的地址溢出。检查失败时会触发陷阱。原始指针不含长度信息。请在宿主端验证外部缓冲区的长度，并以切片传递。

`--opt-report` 按循环逐行输出 JSON，说明优化结果和跳过原因。CI 跟踪编译时间和 Wasm 执行时间，在 Chromium、Firefox 和 WebKit 中运行示例。Linux 和 Windows 可执行文件通过版本及 SHA-256 检查后才会打包。macOS 真机验证独立运行。[兼容性策略与检查范围](docs/deployment.md)

```sh
cupbokki kernel.bokki --safe --validate
cupbokki kernel.bokki --safe --optimize 2 --opt-report --validate > loops.jsonl
```

### 实验性循环优化

运行 `cupbokki kernel.bokki --optimize 2 --validate` 可将循环不变量移到循环外，并自动向量化符合条件的数组运算。生成 SIMD 指令后，运行环境也需要支持 SIMD。默认级别仍为 1。

## WebGL2 平滑着色

渲染器在相邻三角形的共享顶点间插值法线和颜色。下方的地形与布料示例采用相同的光照模型。

[![三维地形](docs/screenshots/terrain-3d.png)](https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=zh-CN)

在无头 Chrome 的 SwiftShader 环境下，以 880 × 504 渲染时，布料和物理示例的单帧耗时中位数分别为 **15.65 ms** 和 **90.29 ms**。预热 5 帧后测量 30 帧，包含同步开销，不含模拟时间。 [渲染原始数据](docs/render-benchmarks.json)

## 语言和工具特性

- **10 个关键字。** 支持静态类型函数、结构体、指针和数组视图。数值类型转换需要显式指定。
- **SIMD 和内存管理。** 支持 128 位向量运算。可以使用 `heap` 批量释放内存，也可以使用 `allocator` 逐块释放。标准模块内置于可执行文件中。
- **两种输入格式。** 可以直接汇编 `.wat` 文件，也可以查看 bokki 生成的指令。用 `--jobs` 改变并行度后，输出仍逐字节一致。
- **开发工具。** [精简参考手册](docs/reference.txt)汇总了语法和 API。`./cupbokki speed.bokki --check --diagnostics json` 将 JSON 诊断信息写入标准错误流，不生成文件。

<details>
<summary>从源码构建</summary>

在仓库根目录使用 **Go 1.27 或更高版本**构建。

[CI](.github/workflows/verify.yml) 在 Linux 和 Windows 上使用 `CGO_ENABLED=0` 进行测试。[macOS 测试](.github/workflows/macos.yml)单独运行，只有在目标架构上通过验证的文件才会加入[发布页](https://github.com/multteog/cupbokki/releases/tag/v0.1.0-rc.2)。

```sh
go build ./command/cupbokki
```

可用以下命令安装 CLI。

```sh
go install github.com/multteog/cupbokki/command/cupbokki@v0.1.0-rc.2
```

</details>

## 测试与参考资料

[含 2,000 个函数的 WAT 基准测试](internal/wat/benchmark_test.go)中，汇编耗时 **4.91 ms**，输出文本耗时 **3.29 ms**。数据为 Go 1.27.5、GOMAXPROCS=32 环境下每轮运行 100 次，取 9 轮平均耗时的中位数。

[体积回归测试](tests/size_corpus/)中 13 个程序的编译产物共 **30,688 字节**。[WebAssembly 官方测试套件](tests/specification/README.md)中选取的 155 个文件共 **54,099 条命令**，全部通过。复现测试需要安装 Node.js 并获取指定版本的测试套件。

[示例验证](tests/quality/examples.mjs)使用两种输入规模分别运行 39 项工作负载，比较导出的状态、绘制元素数量和输出缓冲区。检查范围包括未保存在状态中的地形网格和射线命中的三角形 ID。

```sh
go test -count=1 ./...
```

[标准库](docs/standard-library.md) · [JavaScript 集成](docs/javascript-host.md) · [从 C 移植](docs/porting-from-c.md) · [诊断代码](docs/diagnostics.md)

**0.1.0-rc.2 · 预发布版** · [MIT](LICENSE) © 2026 multteog · [第三方声明](THIRD_PARTY_NOTICES.md)
