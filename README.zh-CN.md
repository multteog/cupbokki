<div align="center">

<img src="examples/paper-cup.svg" width="116" height="116" alt="CUPBOKKI">

[English](README.md) &nbsp; · &nbsp; [한국어](README.ko.md) &nbsp; · &nbsp; [日本語](README.ja.md) &nbsp; · &nbsp; **简体中文**

# CUPBOKKI

只需一个 Go 可执行文件，即可将 **bokki script** 或 **WebAssembly 文本格式**的代码编译为 Wasm。<br>宿主可直接调用导出的函数，无需额外的运行时或 JavaScript 包装代码。

**[▶ 运行 13 个示例](https://multteog.github.io/cupbokki/?lang=zh-CN)** · [工具优势](#为什么使用-cupbokki) · [基准测试](#示例实测数据) · [语言规范](docs/language.md) · [命令行和 Go API](docs/command-line.md)

</div>

| 二维流体 · 16,000 个粒子 | 三维布料 · 16,384 个粒子 |
| :---: | :---: |
| [![二维流体 · 16,000 个粒子](docs/screenshots/fluid-2d.png)](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=zh-CN) | [![三维布料 · 16,384 个粒子](docs/screenshots/cloth-3d.png)](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=zh-CN) |

流体模拟的 Wasm 模块只有 **6,981 字节**，布料模拟的模块为 **9,268 字节**。模块将计算结果写入线性内存，WebGL2 渲染器通过类型化数组读取这些数据。这里的大小只计算模拟模块。

## 13 个示例

**[打开在线示例列表](https://multteog.github.io/cupbokki/?lang=zh-CN)** · 点击预览图或标题，即可在支持 WebGL2 的浏览器中运行，无需安装。

| 预览 | 运行 | 看点 | 源码 |
| :---: | --- | --- | :---: |
| <a href="https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=zh-CN"><img src="docs/screenshots/fluid-2d.png" width="144" alt="二维流体"></a> | [▶ 二维流体](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=zh-CN) | 16,000 个粒子形成的波浪 | [bokki](examples/example-fluid-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=zh-CN"><img src="docs/screenshots/cloth-3d.png" width="144" alt="三维布料"></a> | [▶ 三维布料](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=zh-CN) | 风力、张力与球体碰撞 | [bokki](examples/example-cloth-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=zh-CN"><img src="docs/screenshots/physics-2d.png" width="144" alt="二维物理"></a> | [▶ 二维物理](https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=zh-CN) | 10,000 个刚体的碰撞 | [bokki](examples/example-physics-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=zh-CN"><img src="docs/screenshots/physics-3d.png" width="144" alt="三维物理"></a> | [▶ 三维物理](https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=zh-CN) | 4,000 个球体和箱子的掉落与堆叠 | [bokki](examples/example-physics-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=zh-CN"><img src="docs/screenshots/crowd-2d.png" width="144" alt="二维人群"></a> | [▶ 二维人群](https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=zh-CN) | 20,000 个智能体在交叉路口相互避让 | [bokki](examples/example-crowd-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-crowd-3d/index.html?lang=zh-CN"><img src="docs/screenshots/crowd-3d.png" width="144" alt="三维群集"></a> | [▶ 三维群集](https://multteog.github.io/cupbokki/example-crowd-3d/index.html?lang=zh-CN) | 群体绕开障碍物和捕食者 | [bokki](examples/example-crowd-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-pathfinding-2d/index.html?lang=zh-CN&amp;variant=mesh"><img src="docs/screenshots/pathfinding-2d.png" width="144" alt="二维寻路"></a> | [▶ 二维寻路](https://multteog.github.io/cupbokki/example-pathfinding-2d/index.html?lang=zh-CN&variant=mesh) | 绘制墙壁，观察导航网格上的路径变化 | [bokki](examples/example-pathfinding-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-pathfinding-3d/index.html?lang=zh-CN"><img src="docs/screenshots/pathfinding-3d.png" width="144" alt="三维寻路"></a> | [▶ 三维寻路](https://multteog.github.io/cupbokki/example-pathfinding-3d/index.html?lang=zh-CN) | 穿越起伏地形的路线 | [bokki](examples/example-pathfinding-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=zh-CN"><img src="docs/screenshots/raycasting-2d.png" width="144" alt="二维光影"></a> | [▶ 二维光影](https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=zh-CN) | 65,536 条射线勾勒阴影边缘 | [bokki](examples/example-raycasting-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=zh-CN"><img src="docs/screenshots/raycasting-3d.png" width="144" alt="三维光线追踪"></a> | [▶ 三维光线追踪](https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=zh-CN) | 用 CPU 追踪运动物体及其阴影 | [bokki](examples/example-raycasting-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=zh-CN"><img src="docs/screenshots/terrain-3d.png" width="144" alt="三维地形"></a> | [▶ 三维地形](https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=zh-CN) | 用分形噪声生成平滑地形 | [bokki](examples/example-terrain-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-template/index.html?lang=zh-CN"><img src="docs/screenshots/template.png" width="144" alt="二维引力"></a> | [▶ 二维引力](https://multteog.github.io/cupbokki/example-template/index.html?lang=zh-CN) | 以 2,000 个粒子的引力相互作用为入门示例 | [bokki](examples/example-template/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-template-3d/index.html?lang=zh-CN"><img src="docs/screenshots/template-3d.png" width="144" alt="三维立体"></a> | [▶ 三维立体](https://multteog.github.io/cupbokki/example-template-3d/index.html?lang=zh-CN) | 以弹跳的立体为入门示例 | [bokki](examples/example-template-3d/scene.bokki) |

## 为什么使用 CUPBOKKI

**只把需要的计算交给 Wasm。** 下方的 64 字节示例只导出一个函数，宿主可以直接调用。流体示例则通过类型化数组读取线性内存，获取 16,000 个粒子的位置无需调用 16,000 次函数。

**便于检查和复现构建结果。** 同时输出 Wasm 和可读的 WAT，直接查看生成的指令。命令行和 [Go API](docs/command-line.md#go-api) 使用同一个编译器，标准模块也已内置于可执行文件中。

## 用 64 字节的模块从两个速度分量计算速率

在仓库根目录使用 **Go 1.27 或更高版本**构建。CUPBOKKI 只依赖 Go 标准库，无需 C 编译器。运行下面的示例还需要 Node.js。

[CI](.github/workflows/verify.yml) 在 Linux、macOS 和 Windows 上均使用 `CGO_ENABLED=0` 构建和测试。要使用相同的设置，请在 POSIX shell 中执行 `export CGO_ENABLED=0`，或在 PowerShell 中执行 `$env:CGO_ENABLED = '0'`。

```sh
go build ./command/cupbokki
```

可用以下命令安装 CLI。

```sh
go install github.com/multteog/cupbokki/command/cupbokki@latest
```

将以下代码保存为 `speed.bokki`。编译器会把 `f32.sqrt` 直接转换为 WebAssembly 的平方根指令。

```bokki
export f32 speed(f32 vx, f32 vy) {
    return f32.sqrt(vx * vx + vy * vy);
}
```

同时生成二进制文件和便于阅读的 `.wat` 文本文件。使用 PowerShell 时，请将 `./cupbokki` 替换为 `.\cupbokki.exe`。

```sh
./cupbokki speed.bokki --validate --wasm --wat
```

将以下代码保存为 `speed.cjs`，运行 `node speed.cjs`，输出为 `5`。使用 0.1.0 编译的这个模块大小为 64 字节，没有导入项。

```js
const { readFileSync } = require('node:fs');
const bytes = readFileSync('speed.wasm');
const instance = new WebAssembly.Instance(new WebAssembly.Module(bytes));
console.log(instance.exports.speed(3, 4));
```

## 语言和工具特性

- **10 个关键字。** 支持静态类型函数、结构体、指针和数组视图。数值类型转换需要显式指定。
- **SIMD 和内存管理。** 支持 128 位向量运算。可以使用 `heap` 批量释放内存，也可以使用 `allocator` 逐块释放。标准模块内置于可执行文件中。
- **两种输入格式。** 可以直接汇编 `.wat` 文件，也可以查看 bokki 生成的指令。用 `--jobs` 改变并行度后，输出仍逐字节一致。
- **开发工具。** [精简参考手册](docs/reference.txt)汇总了语法和 API。`./cupbokki speed.bokki --check --diagnostics json` 将 JSON 诊断信息写入标准错误流，不生成文件。

## 示例实测数据

| 三维物理 · 4,000 个刚体 | 二维寻路 · 导航网格 |
| :---: | :---: |
| [![三维物理 · 4,000 个刚体](docs/screenshots/physics-3d.png)](https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=zh-CN) | [![二维寻路 · 导航网格](docs/screenshots/pathfinding-2d.png)](https://multteog.github.io/cupbokki/example-pathfinding-2d/index.html?lang=zh-CN&variant=mesh) |

| 示例 | 每步工作量 | Wasm 大小（字节） | 中位数 | 第 95 百分位数 |
| --- | ---: | ---: | ---: | ---: |
| [二维流体](examples/example-fluid-2d/scene.bokki) | 16,000 个粒子 | 6,981 | 4.227 ms | 4.520 ms |
| [三维布料](examples/example-cloth-3d/scene.bokki) | 16,384 个粒子 | 9,268 | 0.980 ms | 1.040 ms |
| [三维物理](examples/example-physics-3d/scene.bokki) | 4,000 个刚体 | 21,755 | 2.117 ms | 2.940 ms |
| [二维寻路](examples/example-pathfinding-2d/scene.bokki) | 512 次路径查询 | 19,300 | 10.049 ms | 11.439 ms |

本次测量使用 AMD Ryzen AI Max+ 395、Windows x64 和 Node.js 26.12.1。随机种子为 1，预热 50 步后测量 200 步。表中时间为单步模拟耗时，不含初始化和渲染。实际结果因运行环境而异。[原始数据](docs/benchmarks.json)

在仓库根目录构建示例后，可运行基准测试，或启动服务并访问 [127.0.0.1:8377](http://127.0.0.1:8377/?lang=zh-CN)。使用 macOS 或 Linux 时，请先执行 `export CUPBOKKI="$PWD/cupbokki"`。

```sh
node examples/tools/build.js
node examples/tools/bench_wasm.js
node examples/tools/serve.js
```

## WebGL2 平滑着色

渲染器在相邻三角形的共享顶点间插值法线和颜色。下方的地形与布料示例采用相同的光照模型。

[![三维地形](docs/screenshots/terrain-3d.png)](https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=zh-CN)

在无头 Chrome 的 SwiftShader 环境下，以 880 × 504 渲染时，布料和物理示例的单帧耗时中位数分别为 **15.65 ms** 和 **90.29 ms**。预热 5 帧后测量 30 帧，包含同步开销，不含模拟时间。 [渲染原始数据](docs/render-benchmarks.json)

## 测试与参考资料

[含 2,000 个函数的 WAT 基准测试](internal/wat/benchmark_test.go)中，汇编耗时 **5.04 ms**，输出文本耗时 **3.30 ms**。数据为 Go 1.27.5、GOMAXPROCS=32 环境下各测量 4 次的中位数。

[体积回归测试](tests/size_corpus/)中 13 个程序的编译产物共 **31,465 字节**。[WebAssembly 官方测试套件](tests/specification/README.md)中选取的 155 个文件共 **54,099 条命令**，全部通过。复现测试需要安装 Node.js 并获取指定版本的测试套件。

```sh
go test -count=1 ./...
```

[标准库](docs/standard-library.md) · [JavaScript 集成](docs/javascript-host.md) · [从 C 移植](docs/porting-from-c.md) · [诊断代码](docs/diagnostics.md)

**0.1.0 · 预发布版** · [MIT](LICENSE) © 2026 multteog · [第三方声明](THIRD_PARTY_NOTICES.md)
