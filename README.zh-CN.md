<div align="center">

<img src="examples/paper-cup.svg" width="116" height="116" alt="CUPBOKKI">

[English](README.md) &nbsp; · &nbsp; [한국어](README.ko.md) &nbsp; · &nbsp; [日本語](README.ja.md) &nbsp; · &nbsp; **简体中文**

# CUPBOKKI

开发 CUPBOKKI 的初衷是把 Web 应用中的计算部分单独编译为 WebAssembly。<br>一个可执行文件即可将 **bokki script** 或 **WAT** 转换为 `.wasm` 文件。

[下载](#下载) · [30 个示例](https://multteog.github.io/cupbokki/?lang=zh-CN) · [实测数据](#示例实测数据) · [语言规范](docs/language.md) · [命令行和 Go API](docs/command-line.md)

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

## 30 个示例

| 二维流体 · 16,000 个粒子 | 三维布料 · 16,384 个粒子 |
| :---: | :---: |
| [![二维流体 · 16,000 个粒子](docs/screenshots/fluid-2d.png)](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=zh-CN) | [![三维布料 · 16,384 个粒子](docs/screenshots/cloth-3d.png)](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=zh-CN) |

流体模拟的 Wasm 模块只有 **6,568 字节**，布料模拟的模块为 **8,766 字节**。模块将计算结果写入线性内存，WebGL2 渲染器通过类型化数组读取这些数据。这里的大小只计算模拟模块。

**[打开在线示例列表](https://multteog.github.io/cupbokki/?lang=zh-CN)** · 点击预览图或标题，即可在支持 WebGL2 的浏览器中运行，无需安装。

在光线追踪和路径追踪示例中，拖动球体或发光的光源，反射和阴影会实时更新。拖动背景旋转视角，按住 Shift 拖动平移，滚轮或双指捏合缩放。双击或按 `Home` 仅重置视角，选择**重置场景**还会还原球体和光源的位置。
在**城市剔除**中，左右拖动旋转视角，上下拖动前进或后退。小地图标出视野以及显示、被遮挡和视野外的建筑。可分别切换视锥、遮挡和背面剔除。

在**四个 GI 示例**中拖动光源或方块时，阴影和一次漫反射产生的间接光会实时更新。拖动背景或按住 Shift 拖动可旋转视角，滚轮缩放，双击重置视角。地面直接光分辨率为 160×160，间接光默认为 32×32。软阴影采用近似计算。SVOGI、SDFGI 和探针仍按体素判断占用状态。

**移动方块的性能 · GI 分辨率 32**

下方示例表中的倍率在物体静止时测得。单独的[移动基准测试](examples/tools/lighting-motion.js)包括移动方块、重建体素数据以及更新可见性和光照。Wasm 耗时包含共用的 JS 场景处理。Node.js 预热 50 次后测量 200 次，取中位数。最后一列为 [Chromium](tests/browser/lighting.mjs) 单独预热 15 帧后测量 60 帧的中位数，包括 960×540 绘制和像素回读。

| GI | Wasm 计算 | JS 计算 | Chromium 帧时间 |
| --- | ---: | ---: | ---: |
| VXGI | 0.3540 ms | 0.4515 ms | 8.75 ms |
| SVOGI | 0.988 ms | 1.262 ms | 9.1 ms |
| SDFGI | 3.082 ms | 3.137 ms | 11.5 ms |
| Voxel probes | 0.341 ms | 0.482 ms | 8.0 ms |

与 `056826d` 的 [VXGI 移动对比](examples/tools/vxgi-motion.js)逐帧轮换执行顺序，重复 6 轮。各轮中位数的中位数为 Wasm 0.5932→0.3540 ms，JS 0.7453→0.4515 ms。各引擎将移动表面按权重写入相邻体素，读取时也进行插值。墙面与地面的锥追踪路径会缓存，方块表面的间接光在采样点间插值。方块每次移动 0.01，共 400 次，间接光单通道最大变化量从 0.2561 降至 0.0075。工作缓冲区从 758,592 增至 967,856 字节，模块从 2,750 增至 5,004 字节。

五个新增渲染示例使用 `8d05dda`，其他示例使用 `v0.1.0-rc.2`。 每种规模预热 50 步，测量 200 步。**JS ÷ Wasm** 表示相同工作量下单步耗时中位数之比，每行列出不同规模的最小值和最大值。2× 表示 Wasm 耗时为 JS 的一半。测量不计屏幕显示耗时。 [测量数据](examples/results.json)

| 预览 | 运行 | 看点 | JS ÷ Wasm | 源码 |
| :---: | --- | --- | ---: | :---: |
| <a href="https://multteog.github.io/cupbokki/example-raytracing/index.html?lang=zh-CN"><img src="docs/screenshots/raytracing.png" width="144" alt="光线追踪"></a> | [▶ 光线追踪](https://multteog.github.io/cupbokki/example-raytracing/index.html?lang=zh-CN) | 镜面反射和柔和的阴影 | 4.12–4.15× | [bokki](examples/example-raytracing/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=zh-CN"><img src="docs/screenshots/pathtracing.png" width="144" alt="路径追踪"></a> | [▶ 路径追踪](https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=zh-CN) | 间接光产生的色溢与噪点的减少 | 2.24–2.27× | [bokki](examples/example-pathtracing/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=zh-CN"><img src="docs/screenshots/fluid-2d.png" width="144" alt="二维流体"></a> | [▶ 二维流体](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=zh-CN) | 16,000 个粒子形成的波浪 | 7.25–7.53× | [bokki](examples/example-fluid-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=zh-CN"><img src="docs/screenshots/cloth-3d.png" width="144" alt="三维布料"></a> | [▶ 三维布料](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=zh-CN) | 风力、张力与球体碰撞 | 5.09–5.38× | [bokki](examples/example-cloth-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=zh-CN"><img src="docs/screenshots/physics-2d.png" width="144" alt="二维物理"></a> | [▶ 二维物理](https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=zh-CN) | 10,000 个刚体的碰撞 | 2.75–2.88× | [bokki](examples/example-physics-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=zh-CN"><img src="docs/screenshots/physics-3d.png" width="144" alt="三维物理"></a> | [▶ 三维物理](https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=zh-CN) | 4,000 个球体和箱子的掉落与堆叠 | 2.92–3.36× | [bokki](examples/example-physics-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=zh-CN"><img src="docs/screenshots/crowd-2d.png" width="144" alt="二维人群"></a> | [▶ 二维人群](https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=zh-CN) | 20,000 个智能体在交叉路口相互避让 | 2.00–2.41× | [bokki](examples/example-crowd-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-crowd-3d/index.html?lang=zh-CN"><img src="docs/screenshots/crowd-3d.png" width="144" alt="三维群集"></a> | [▶ 三维群集](https://multteog.github.io/cupbokki/example-crowd-3d/index.html?lang=zh-CN) | 群体绕开障碍物和捕食者 | 4.17–4.93× | [bokki](examples/example-crowd-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-pathfinding-2d/index.html?lang=zh-CN&amp;variant=mesh"><img src="docs/screenshots/pathfinding-2d.png" width="144" alt="二维寻路"></a> | [▶ 二维寻路](https://multteog.github.io/cupbokki/example-pathfinding-2d/index.html?lang=zh-CN&variant=mesh) | 绘制墙壁，观察导航网格上的路径变化 | 1.15–1.17× | [bokki](examples/example-pathfinding-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-pathfinding-3d/index.html?lang=zh-CN"><img src="docs/screenshots/pathfinding-3d.png" width="144" alt="三维寻路"></a> | [▶ 三维寻路](https://multteog.github.io/cupbokki/example-pathfinding-3d/index.html?lang=zh-CN) | 穿越起伏地形的路线 | 1.15–1.20× | [bokki](examples/example-pathfinding-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=zh-CN"><img src="docs/screenshots/raycasting-2d.png" width="144" alt="二维光影"></a> | [▶ 二维光影](https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=zh-CN) | 65,536 条射线勾勒阴影边缘 | 2.60–2.65× | [bokki](examples/example-raycasting-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=zh-CN"><img src="docs/screenshots/raycasting-3d.png" width="144" alt="三维光线追踪"></a> | [▶ 三维光线追踪](https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=zh-CN) | 用 CPU 追踪运动物体及其阴影 | 2.11–3.20× | [bokki](examples/example-raycasting-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=zh-CN"><img src="docs/screenshots/terrain-3d.png" width="144" alt="三维地形"></a> | [▶ 三维地形](https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=zh-CN) | 用分形噪声生成平滑地形 | 2.49–2.58× | [bokki](examples/example-terrain-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-template/index.html?lang=zh-CN"><img src="docs/screenshots/template.png" width="144" alt="二维引力"></a> | [▶ 二维引力](https://multteog.github.io/cupbokki/example-template/index.html?lang=zh-CN) | 以 2,000 个粒子的引力相互作用为入门示例 | 6.04–6.12× | [bokki](examples/example-template/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-template-3d/index.html?lang=zh-CN"><img src="docs/screenshots/template-3d.png" width="144" alt="三维立体"></a> | [▶ 三维立体](https://multteog.github.io/cupbokki/example-template-3d/index.html?lang=zh-CN) | 以弹跳的立体为入门示例 | 2.01–3.51× | [bokki](examples/example-template-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-image/index.html?lang=zh-CN"><img src="docs/screenshots/image.png" width="144" alt="图像滤镜"></a> | [▶ 图像滤镜](https://multteog.github.io/cupbokki/example-image/index.html?lang=zh-CN) | 拖入照片并拖动对比 3×3 滤镜效果 | 2.11–2.48× | [bokki](examples/example-image/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fractal/index.html?lang=zh-CN"><img src="docs/screenshots/fractal.png" width="144" alt="曼德勃罗与朱利亚"></a> | [▶ 曼德勃罗与朱利亚](https://multteog.github.io/cupbokki/example-fractal/index.html?lang=zh-CN) | 拖动和缩放探索逃逸时间分形 | 1.03–1.13× | [bokki](examples/example-fractal/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-reaction/index.html?lang=zh-CN"><img src="docs/screenshots/reaction.png" width="144" alt="反应扩散"></a> | [▶ 反应扩散](https://multteog.github.io/cupbokki/example-reaction/index.html?lang=zh-CN) | 绘制反应区域并调节供给和衰减速率 | 1.27–1.32× | [bokki](examples/example-reaction/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=zh-CN"><img src="docs/screenshots/rasterizer.png" width="144" alt="软件光栅化"></a> | [▶ 软件光栅化](https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=zh-CN) | 拖动旋转带纹理和 CPU 阴影贴图的网格 | 1.01–1.16× | [bokki](examples/example-rasterizer/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-neural/index.html?lang=zh-CN"><img src="docs/screenshots/neural.png" width="144" alt="神经网络分类器"></a> | [▶ 神经网络分类器](https://multteog.github.io/cupbokki/example-neural/index.html?lang=zh-CN) | 添加带标签的点并观察决策边界的变化 | 1.19–1.82× | [bokki](examples/example-neural/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fft/index.html?lang=zh-CN"><img src="docs/screenshots/fft.png" width="144" alt="音频频谱 · FFT"></a> | [▶ 音频频谱 · FFT](https://multteog.github.io/cupbokki/example-fft/index.html?lang=zh-CN) | 调节信号频率并观察基 2 FFT 峰值 | 1.30–1.61× | [bokki](examples/example-fft/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-compression/index.html?lang=zh-CN"><img src="docs/screenshots/compression.png" width="144" alt="字节压缩"></a> | [▶ 字节压缩](https://multteog.github.io/cupbokki/example-compression/index.html?lang=zh-CN) | 改变输入模式并比较游程编码与 LZ 引用 | 1.04–1.07× | [bokki](examples/example-compression/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-sorting/index.html?lang=zh-CN"><img src="docs/screenshots/sorting.png" width="144" alt="整数排序"></a> | [▶ 整数排序](https://multteog.github.io/cupbokki/example-sorting/index.html?lang=zh-CN) | 改变输入分布并比较基数排序和归并排序 | 1.51–1.71× | [bokki](examples/example-sorting/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-voxels/index.html?lang=zh-CN"><img src="docs/screenshots/voxels.png" width="144" alt="体素地形"></a> | [▶ 体素地形](https://multteog.github.io/cupbokki/example-voxels/index.html?lang=zh-CN) | 改变地形高度并提取外露面 | 1.20–1.24× | [bokki](examples/example-voxels/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-culling/index.html?lang=zh-CN"><img src="docs/screenshots/culling.png" width="144" alt="城市剔除"></a> | [▶ 城市剔除](https://multteog.github.io/cupbokki/example-culling/index.html?lang=zh-CN) | 调整视野角度，在小地图上查看建筑的可见性 | 1.10–4.23× | [bokki](examples/example-culling/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-vxgi/index.html?lang=zh-CN"><img src="docs/screenshots/vxgi.png" width="144" alt="VXGI · 体素锥追踪"></a> | [▶ VXGI · 体素锥追踪](https://multteog.github.io/cupbokki/example-vxgi/index.html?lang=zh-CN) | 在两层体素中追踪反射光 | 1.21–1.40× | [bokki](examples/example-vxgi/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-svogi/index.html?lang=zh-CN"><img src="docs/screenshots/svogi.png" width="144" alt="SVOGI · 稀疏八叉树"></a> | [▶ SVOGI · 稀疏八叉树](https://multteog.github.io/cupbokki/example-svogi/index.html?lang=zh-CN) | 跳过空区域，查找体素表面 | 1.91–1.95× | [bokki](examples/example-svogi/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-sdfgi/index.html?lang=zh-CN"><img src="docs/screenshots/sdfgi.png" width="144" alt="SDFGI · 距离场"></a> | [▶ SDFGI · 距离场](https://multteog.github.io/cupbokki/example-sdfgi/index.html?lang=zh-CN) | 根据到表面的距离调整光线步长 | 1.84–2.42× | [bokki](examples/example-sdfgi/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-probe-gi/index.html?lang=zh-CN"><img src="docs/screenshots/probe-gi.png" width="144" alt="体素光照探针"></a> | [▶ 体素光照探针](https://multteog.github.io/cupbokki/example-probe-gi/index.html?lang=zh-CN) | 插值网格点存储的方向光照 | 1.48–1.82× | [bokki](examples/example-probe-gi/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-smoke/index.html?lang=zh-CN"><img src="docs/screenshots/smoke.png" width="144" alt="三维流体 · 烟雾"></a> | [▶ 三维流体 · 烟雾](https://multteog.github.io/cupbokki/example-smoke/index.html?lang=zh-CN) | 在压力投影后的三维速度场中拖动烟源 | 1.29–1.36× | [bokki](examples/example-smoke/scene.bokki) |

曼德勃罗和体素地形已重新测量，每组 10 步，交替切换 JS 和 Wasm 的执行顺序。其余行保留原有测量值。分形数据取自曼德勃罗初始视图。两个引擎都跳过主心形和周期 2 圆内部的迭代，并复用坐标严格对称的行。体素按层生成。Wasm 使用 SIMD 同时处理相邻的两个像素或单元。

### RGBA 测试图案的高斯模糊

SIMD 滤镜保留 3×3 窗口中的两列，每个像素只需读取新的一列。包含两种实现的 Wasm 模块从 1,506 减至 1,369 字节。使用 gzip 级别 9 压缩后，大小从 795 增至 826 字节。下表对比 `0c4365f` 与更新后的每帧耗时（毫秒），最后一列按更新后的耗时计算。

| 分辨率 | JS | Wasm 标量 | Wasm SIMD | 标量 ÷ SIMD |
| --- | ---: | ---: | ---: | ---: |
| 1280 × 720 | 21.130 → 14.171 | 5.891 → 5.548 | 1.731 → 1.151 | 4.82× |
| 1920 × 1080 | 48.322 → 46.164 | 13.271 → 12.544 | 4.266 → 3.279 | 3.83× |
| 3840 × 2160 | 193.791 → 185.033 | 52.881 → 50.385 | 17.180 → 13.342 | 3.78× |

在 Windows x64 和 Node.js 26.12.1 上使用默认构建，不计屏幕显示时间。每轮预热 12 帧并计时 25 帧，取 5 轮耗时中位数的中位数。单独测试的 Sobel 滤镜跳过了模糊计算，720p 下 SIMD 耗时从 3.179 降至 1.333 ms。

在此设备上测量 · [Wasm 标量](https://multteog.github.io/cupbokki/example-image/?lang=zh-CN&bench=1&variant=scalar) · [Wasm SIMD](https://multteog.github.io/cupbokki/example-image/?lang=zh-CN&bench=1&variant=simd)

新增的 10 项测试使用合成输入。FFT 分析以 48 kHz 采样的双频信号，分类器使用 XOR 数据训练。导入的照片只在本机处理。

## 示例实测数据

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

### 编译时间与 Wasm 大小

编译器为表达式深度和 Wasm 指令预留存储空间，并根据声明检查未使用的名称。与 `1cee047` 相比，[Go API 基准测试](tests/examples_benchmark_test.go)中编译并验证全部 25 个示例的耗时从 46.794 降至 44.614 ms，内存分配次数从 145,027 降至 106,312 次。默认构建结果共 168,730 字节，与修改前逐字节一致。在 Windows x64 上将源文件缓存到内存后，使用单个工作线程，每轮完整构建 20 次，取 21 轮平均耗时的中位数。

```sh
go test ./tests -run '^$' -bench BenchmarkCompileExamples -benchtime 20x -count 21
```

`--shrink` 适用于源码构建版本，`v0.1.0-rc.2` 下载版尚未包含此选项。它限制内联展开，复用由数组下标计算的字节偏移量，并可在循环外用标量和 `splat` 表示位模式重复的 SIMD 常量。

### 二维光照 · BVH 遍历

[二维射线投射示例](examples/engine/raycast/hierarchy2.bokki)根据射线方向确定包围盒的进入边和离开边。射线沿边界移动时也能检测到交点，包括方向分量为负零的情况。与 `fd76c0b` 相比，默认模块从 9,503 减至 9,463 字节。处理 524,288 条射线的耗时在 Wasm 下从 34.416 降至 29.257 ms，JS 下从 68.304 降至 59.095 ms（Node.js 26.12.1，种子 1，每轮预热 24 步、测量 80 步，取 5 轮中位数的中位数）。

### 三维射线投射 · BVH 的构建与更新

构建 BVH 时复用三角形的分箱编号。物体移动后，跳过仅含静止三角形的子树。着色时复用为射线求交保存的两条三角形边。

| 测量项 · `0a51952` → `815b798` | 默认 | `--shrink` |
| --- | ---: | ---: |
| 首次构建 BVH · moving-256k | 35.877 → 31.143 ms | 36.265 → 32.359 ms |
| 更新 BVH · moving-256k | 2.250 → 1.385 ms | 2.250 → 1.415 ms |
| 射线追踪 · moving-4k | 2.660 → 2.480 ms | 2.650 → 2.510 ms |
| 射线追踪 · moving (16k) | 3.400 → 3.150 ms | 3.390 → 3.210 ms |
| 射线追踪 · moving-64k | 4.070 → 3.790 ms | 4.080 → 3.850 ms |
| 完整单步 · moving-256k | 8.218 → 6.797 ms | 8.407 → 6.931 ms |
| Wasm 大小（字节） | 11,249 → 10,564 | 11,198 → 10,186 |

各版本的编译器分别构建同一版本的示例。测试环境为 Windows x64、Node.js 26.12.1，画面为 32,400 像素。256k 的首次构建时间取 11 个新实例的中位数。4k 的 101 个实例间差异较大。帧耗时取 5 次测试的中位数。每种构建配置下对比的 20,217,600 个帧像素的三角形 ID 和颜色均一致。 [6 种预设的结果、分布和复现步骤](docs/raycast-refit.md)

### Wasm 优化测试结果 · `0a51952` → `2284061`

大小为 25 个模块的总和。对 43 项工作负载分别计算优化前耗时与优化后耗时的比值，再取中位数。结果同时包含编译器和示例代码的改动。

| 构建方式 | 之前的字节数 | 当前字节数 | 耗时比 |
| --- | ---: | ---: | ---: |
| 默认 | 172,188 | 168,730 | 1.004× |
| `--shrink` | 164,041 | 156,753 | 1.007× |
| `--optimize 2` | 172,988 | 169,535 | 1.003× |
| `--safe --optimize 2` | 312,517 | 305,999 | 1.004× |

默认配置下，二维射线投射（`tile-map`）的比值最低，为 0.989 倍，SIMD 图像滤波最高，为 1.456 倍。四种配置中最低的是使用 `--safe --optimize 2` 的三维地形群体移动，为 0.970 倍。较小的差异可能来自测量波动。 [完整测试结果和复现步骤](docs/loop-benchmarks.md)

另与 `0d426ad` 的默认构建进行比较。二维群体移动中的所有个体依次复用同一个邻居距离数组。在 `crossing-2` 中设置 80,000 个个体、每个个体最多 8 个邻居时，距离数组从 2,560,128 减至 32 字节，模块从 17,358 减至 17,317 字节。单步耗时变化很小，从 22.036 降至 21.946 ms（预热 24 步，每次计时 80 步，共 5 次）。

### 默认构建的运行时间

| 三维物理 · 4,000 个刚体 | 二维寻路 · 导航网格 |
| :---: | :---: |
| [![三维物理 · 4,000 个刚体](docs/screenshots/physics-3d.png)](https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=zh-CN) | [![二维寻路 · 导航网格](docs/screenshots/pathfinding-2d.png)](https://multteog.github.io/cupbokki/example-pathfinding-2d/index.html?lang=zh-CN&variant=mesh) |

| 示例 | 每步工作量 | Wasm 大小（字节） | 中位数 | 第 95 百分位数 |
| --- | ---: | ---: | ---: | ---: |
| [二维流体](examples/example-fluid-2d/scene.bokki) | 16,000 个粒子 | 6,568 | 4.060 ms | 4.278 ms |
| [三维布料](examples/example-cloth-3d/scene.bokki) | 16,384 个粒子 | 8,766 | 0.941 ms | 0.955 ms |
| [三维物理](examples/example-physics-3d/scene.bokki) | 4,000 个刚体 | 19,664 | 2.077 ms | 2.885 ms |
| [二维寻路](examples/example-pathfinding-2d/scene.bokki) | 512 次路径查询 | 18,035 | 9.068 ms | 10.322 ms |

本次测量使用 AMD Ryzen AI Max+ 395、Windows x64 和 Node.js 26.12.1。随机种子为 1，预热 50 步后测量 200 步。表中时间为单步模拟耗时，不含初始化和渲染。实际结果因运行环境而异。[原始数据](docs/benchmarks.json)

流体示例在每个子步只记录一次邻近粒子的范围。使用 16,000 个粒子另与 `3b24ea7` 对比，Wasm 单步耗时从 4.140 降至 4.034 ms（5 轮平均耗时的中位数）。模块减少了 90 字节，此时网格所需的临时内存增加了约 213 KiB。

布料模拟的两种横向约束共用计算逻辑，每次并行计算四个四边形的拉伸程度。接触地面时，固定粒子保持原位。另与 `0213767` 对比，默认模块从 9,123 减至 8,766 字节。使用 16,384 个粒子，5 轮测试的单步耗时中位数从 0.961 降至 0.920 ms。

[软件光栅化器](examples/example-rasterizer/scene.bokki)对每个三角形只裁剪一次绘制范围，阴影内的像素跳过法线插值和镜面反射计算。与 `d0885bd` 相比，在 512 × 512 分辨率下，Wasm 每帧耗时从 10.586 降至 8.765 ms（不含屏幕显示，取 5 轮平均耗时的中位数）。默认模块从 2,770 减至 2,522 字节，使用 gzip 级别 9 压缩后则从 1,315 增至 1,395 字节。

二维和三维寻路在首次查询时计算每条通道两端的预留比例，供 A* 搜索和路径平滑共用。另与 `06a2dd4` 对比，每步查询 512 条路径时，Wasm 耗时从 10.09 降至 9.08 ms（二维），从 3.52 降至 3.08 ms（三维）。数据取 5 轮平均耗时的中位数。两个默认构建的模块各增加 152 字节，每条有向连接需要 8 字节缓存。

物理示例直接使用物体所占的网格编号，三维求解器复用了读写速度的 SIMD 代码。在相同条件下另行与 `6fc5aed` 比较，5 轮测试的单步耗时中位数分别为二维 10,000 个刚体 1.912 → 1.858 ms、三维 4,000 个刚体 2.151 → 2.096 ms。Wasm 大小分别从 15,271 降至 14,709 字节、从 21,004 降至 19,667 字节。

<details>
<summary>复现测量结果</summary>

在仓库根目录构建示例后，可运行基准测试，或启动服务并访问 [127.0.0.1:8377](http://127.0.0.1:8377/?lang=zh-CN)。使用 macOS 或 Linux 时，请先执行 `export CUPBOKKI="$PWD/cupbokki"`。

```sh
node examples/tools/build.js
node examples/tools/bench_wasm.js
node examples/tools/serve.js
```

</details>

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

[示例验证](tests/quality/examples.mjs)使用两种输入规模分别运行 43 项工作负载，比较导出的状态、绘制元素数量和输出缓冲区。检查范围包括未保存在状态中的地形网格和射线命中的三角形 ID。

```sh
go test -count=1 ./...
```

[标准库](docs/standard-library.md) · [JavaScript 集成](docs/javascript-host.md) · [从 C 移植](docs/porting-from-c.md) · [诊断代码](docs/diagnostics.md)

**0.1.0-rc.2 · 预发布版** · [MIT](LICENSE) © 2026 multteog · [第三方声明](THIRD_PARTY_NOTICES.md)
