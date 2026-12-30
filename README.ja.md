<div align="center">

<img src="examples/paper-cup.svg" width="116" height="116" alt="CUPBOKKI">

[English](README.md) &nbsp; · &nbsp; [한국어](README.ko.md) &nbsp; · &nbsp; **日本語** &nbsp; · &nbsp; [简体中文](README.zh-CN.md)

# CUPBOKKI

Web アプリの計算部分だけを WebAssembly に切り出すために作ったコンパイラです。<br>実行ファイルひとつで **bokki script** または **WAT** を `.wasm` に変換します。

[ダウンロード](#ダウンロード) · [22 のサンプル・31 シーン](https://multteog.github.io/cupbokki/?lang=ja) · [実測値](#サンプルの実測値) · [言語仕様](docs/language.md) · [CLI と Go API](docs/command-line.md)

</div>

## ダウンロード

標準モジュールは実行ファイルに含まれています。Wasm の生成に Go、C コンパイラ、Node.js は不要です。

| OS | 実行ファイル |
| --- | --- |
| Windows x64 | [cupbokki.exe](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.2/cupbokki.exe) |
| Linux x64 | [cupbokki](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.2/cupbokki) |

macOS 版のダウンロードとチェックサムは、各アーキテクチャの実機検証に合格した後でこの表に追加されます。

[v0.1.0-rc.2](https://github.com/multteog/cupbokki/releases/tag/v0.1.0-rc.2) · [SHA-256](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.2/SHA256SUMS)

## 最初の Wasm モジュール

次のコードを実行ファイルと同じフォルダに `speed.bokki` として保存します。速度の水平成分と垂直成分から速さを求める関数です。

```bokki
export f32 speed(f32 vx, f32 vy) {
    return f32.sqrt(vx * vx + vy * vy);
}
```

そのフォルダで OS に応じたコマンドを実行すると、`speed.wasm` が生成されます。この例では **64 バイト**で、インポートはありません。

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
<summary>Node.js で結果を確認する</summary>

同じフォルダに次のコードを `speed.mjs` として保存し、`node speed.mjs` を実行すると `5` が表示されます。

```js
import { readFileSync } from 'node:fs';
const bytes = readFileSync('speed.wasm');
const instance = new WebAssembly.Instance(new WebAssembly.Module(bytes));
console.log(instance.exports.speed(3, 4));
```

</details>

## 22 のサンプル・31 シーン

| 2D 流体 · 粒子 16,000 個 | 3D クロス · 粒子 16,384 個 |
| :---: | :---: |
| [![2D 流体 · 粒子 16,000 個](docs/screenshots/fluid-2d.png)](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=ja) | [![3D クロス · 粒子 16,384 個](docs/screenshots/cloth-3d.png)](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=ja) |

流体を計算する Wasm モジュールは **6,568 バイト**、布の動きを計算するモジュールは **8,766 バイト**です。各モジュールが線形メモリに書き込んだ状態を、WebGL2 レンダラーが型付き配列で読み取ります。サイズはシミュレーション用モジュールのみの値です。

**[サンプル一覧を開く](https://multteog.github.io/cupbokki/?lang=ja)** · 画像またはタイトルを選ぶと、WebGL2 対応ブラウザでそのまま実行できます。インストールは不要です。

一覧または各シーン上部でモードを選択できます。[一覧の倍率](examples/results.json)は 50 回の予備実行後に 200 回計測した JS と Wasm の中央値の比です。描画を除き、入力サイズごとの範囲を示します。

| プレビュー | 実行 | 見どころ | JS ÷ Wasm | ソース |
| :---: | --- | --- | ---: | :---: |
| <a href="https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=ja"><img src="docs/screenshots/mesh-voxels.png" width="144" alt="動的メッシュのボクセル化"></a> | [▶ 動的メッシュのボクセル化](https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=ja) | メッシュを動かし 128³ 格子の断面を確認 | 1.52–2.10× | [bokki](examples/example-mesh-voxels/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raytracing/index.html?lang=ja"><img src="docs/screenshots/raytracing.png" width="69" alt="レイトレーシング"></a> <a href="https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=ja"><img src="docs/screenshots/pathtracing.png" width="69" alt="パストレーシング"></a> | **光線・経路追跡**<br>[▶ レイトレーシング](https://multteog.github.io/cupbokki/example-raytracing/index.html?lang=ja)<br>[▶ パストレーシング](https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=ja) | 鏡面反射と柔らかな影<br>間接光による色移りとノイズの減少 | 4.12–4.15×<br>2.24–2.27× | [Ray tracing](examples/example-raytracing/scene.bokki)<br>[Path tracing](examples/example-pathtracing/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=ja"><img src="docs/screenshots/fluid-2d.png" width="144" alt="2D 流体"></a> | [▶ 2D 流体](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=ja) | 粒子 16,000 個で表現する波 | 7.25–7.53× | [bokki](examples/example-fluid-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=ja"><img src="docs/screenshots/cloth-3d.png" width="144" alt="3D クロス"></a> | [▶ 3D クロス](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=ja) | 風や張力、球との衝突 | 5.09–5.38× | [bokki](examples/example-cloth-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=ja"><img src="docs/screenshots/physics-2d.png" width="69" alt="2D 物理"></a> <a href="https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=ja"><img src="docs/screenshots/physics-3d.png" width="69" alt="3D 物理"></a> | **剛体物理**<br>[▶ 2D 物理](https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=ja)<br>[▶ 3D 物理](https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=ja) | 剛体 10,000 個の衝突<br>球と箱 4,000 個の落下と積み重なり | 2.75–2.88×<br>2.92–3.36× | [2D](examples/example-physics-2d/scene.bokki)<br>[3D](examples/example-physics-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=ja"><img src="docs/screenshots/crowd-2d.png" width="69" alt="2D 群衆"></a> <a href="https://multteog.github.io/cupbokki/example-crowd-3d/index.html?lang=ja"><img src="docs/screenshots/crowd-3d.png" width="69" alt="3D 群れ"></a> | **群集移動**<br>[▶ 2D 群衆](https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=ja)<br>[▶ 3D 群れ](https://multteog.github.io/cupbokki/example-crowd-3d/index.html?lang=ja) | 交差点ですれ違う 20,000 人<br>障害物や捕食者を避ける群れ | 2.00–2.41×<br>4.17–4.93× | [2D](examples/example-crowd-2d/scene.bokki)<br>[3D](examples/example-crowd-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-pathfinding-2d/index.html?lang=ja&amp;variant=mesh"><img src="docs/screenshots/pathfinding-2d.png" width="69" alt="2D 経路探索"></a> <a href="https://multteog.github.io/cupbokki/example-pathfinding-3d/index.html?lang=ja"><img src="docs/screenshots/pathfinding-3d.png" width="69" alt="3D 経路探索"></a> | **経路探索**<br>[▶ 2D 経路探索](https://multteog.github.io/cupbokki/example-pathfinding-2d/index.html?lang=ja&variant=mesh)<br>[▶ 3D 経路探索](https://multteog.github.io/cupbokki/example-pathfinding-3d/index.html?lang=ja) | 壁を描いてナビメッシュ上の経路を変更<br>起伏のある地形を横断する経路 | 1.15–1.17×<br>1.15–1.20× | [2D](examples/example-pathfinding-2d/scene.bokki)<br>[3D](examples/example-pathfinding-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=ja"><img src="docs/screenshots/raycasting-2d.png" width="69" alt="2D 光と影"></a> <a href="https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=ja"><img src="docs/screenshots/raycasting-3d.png" width="69" alt="3D レイトレーシング"></a> | **レイキャスティング**<br>[▶ 2D 光と影](https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=ja)<br>[▶ 3D レイトレーシング](https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=ja) | 光線 65,536 本で描く影の輪郭<br>CPU で描く動く物体と影 | 2.60–2.65×<br>2.11–3.20× | [2D](examples/example-raycasting-2d/scene.bokki)<br>[3D](examples/example-raycasting-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=ja"><img src="docs/screenshots/terrain-3d.png" width="144" alt="3D 地形"></a> | [▶ 3D 地形](https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=ja) | フラクタルノイズから滑らかな地形を生成 | 2.49–2.58× | [bokki](examples/example-terrain-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-template/index.html?lang=ja"><img src="docs/screenshots/template.png" width="69" alt="2D 重力"></a> <a href="https://multteog.github.io/cupbokki/example-template-3d/index.html?lang=ja"><img src="docs/screenshots/template-3d.png" width="69" alt="3D 立体"></a> | **基本シーン**<br>[▶ 2D 重力](https://multteog.github.io/cupbokki/example-template/index.html?lang=ja)<br>[▶ 3D 立体](https://multteog.github.io/cupbokki/example-template-3d/index.html?lang=ja) | 粒子 2,000 個の重力相互作用を使った入門例<br>立体が跳ねる入門例 | 6.04–6.12×<br>2.01–3.51× | [2D](examples/example-template/scene.bokki)<br>[3D](examples/example-template-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-image/index.html?lang=ja"><img src="docs/screenshots/image.png" width="144" alt="画像フィルター"></a> | [▶ 画像フィルター](https://multteog.github.io/cupbokki/example-image/index.html?lang=ja) | 写真をドロップしてドラッグで3×3フィルターを比較 | 2.11–2.48× | [bokki](examples/example-image/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fractal/index.html?lang=ja"><img src="docs/screenshots/fractal.png" width="144" alt="マンデルブロとジュリア"></a> | [▶ マンデルブロとジュリア](https://multteog.github.io/cupbokki/example-fractal/index.html?lang=ja) | ドラッグとズームで発散時間フラクタルを探索 | 1.03–1.13× | [bokki](examples/example-fractal/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-reaction/index.html?lang=ja"><img src="docs/screenshots/reaction.png" width="144" alt="反応拡散"></a> | [▶ 反応拡散](https://multteog.github.io/cupbokki/example-reaction/index.html?lang=ja) | 物質を描き足して供給率と減衰率を調整 | 1.27–1.32× | [bokki](examples/example-reaction/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=ja"><img src="docs/screenshots/rasterizer.png" width="144" alt="ソフトウェアラスタライザー"></a> | [▶ ソフトウェアラスタライザー](https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=ja) | ドラッグでテクスチャとCPUシャドウマップ付きのメッシュを回転 | 1.01–1.16× | [bokki](examples/example-rasterizer/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-neural/index.html?lang=ja"><img src="docs/screenshots/neural.png" width="144" alt="ニューラル分類器"></a> | [▶ ニューラル分類器](https://multteog.github.io/cupbokki/example-neural/index.html?lang=ja) | ラベル付きの点を追加し決定境界の学習を観察 | 1.19–1.82× | [bokki](examples/example-neural/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fft/index.html?lang=ja"><img src="docs/screenshots/fft.png" width="144" alt="音声スペクトル · FFT"></a> | [▶ 音声スペクトル · FFT](https://multteog.github.io/cupbokki/example-fft/index.html?lang=ja) | 信号周波数を変えて基数2 FFTのピークを確認 | 1.30–1.61× | [bokki](examples/example-fft/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-compression/index.html?lang=ja"><img src="docs/screenshots/compression.png" width="144" alt="バイト圧縮"></a> | [▶ バイト圧縮](https://multteog.github.io/cupbokki/example-compression/index.html?lang=ja) | 入力パターンごとに連長圧縮とLZ参照を比較 | 1.04–1.07× | [bokki](examples/example-compression/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-sorting/index.html?lang=ja"><img src="docs/screenshots/sorting.png" width="144" alt="整数ソート"></a> | [▶ 整数ソート](https://multteog.github.io/cupbokki/example-sorting/index.html?lang=ja) | 入力分布を変えて基数ソートとマージソートを比較 | 1.51–1.71× | [bokki](examples/example-sorting/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-voxels/index.html?lang=ja"><img src="docs/screenshots/voxels.png" width="144" alt="ボクセル地形"></a> | [▶ ボクセル地形](https://multteog.github.io/cupbokki/example-voxels/index.html?lang=ja) | 地形の高さを変えて露出面を抽出 | 1.20–1.24× | [bokki](examples/example-voxels/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-culling/index.html?lang=ja"><img src="docs/screenshots/culling.png" width="144" alt="都市のカリング"></a> | [▶ 都市のカリング](https://multteog.github.io/cupbokki/example-culling/index.html?lang=ja) | 視野角を変えてミニマップで建物の可視性を確認 | 1.10–4.23× | [bokki](examples/example-culling/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-vxgi/index.html?lang=ja"><img src="docs/screenshots/vxgi.png" width="69" alt="VXGI · ボクセルコーン追跡"></a> <a href="https://multteog.github.io/cupbokki/example-svogi/index.html?lang=ja"><img src="docs/screenshots/svogi.png" width="69" alt="SVOGI · 疎な八分木"></a> <a href="https://multteog.github.io/cupbokki/example-sdfgi/index.html?lang=ja"><img src="docs/screenshots/sdfgi.png" width="69" alt="SDFGI · 距離場"></a> <a href="https://multteog.github.io/cupbokki/example-probe-gi/index.html?lang=ja"><img src="docs/screenshots/probe-gi.png" width="69" alt="ボクセル光プローブ"></a> | **ボクセル大域照明**<br>[▶ VXGI · ボクセルコーン追跡](https://multteog.github.io/cupbokki/example-vxgi/index.html?lang=ja)<br>[▶ SVOGI · 疎な八分木](https://multteog.github.io/cupbokki/example-svogi/index.html?lang=ja)<br>[▶ SDFGI · 距離場](https://multteog.github.io/cupbokki/example-sdfgi/index.html?lang=ja)<br>[▶ ボクセル光プローブ](https://multteog.github.io/cupbokki/example-probe-gi/index.html?lang=ja) | 二重のボクセル空間で反射光を追跡<br>空の領域を飛ばしてボクセル表面を探索<br>表面までの距離に応じて光線の歩幅を調整<br>格子点の方向別照明を補間 | 1.21–1.40×<br>1.91–1.95×<br>1.84–2.42×<br>1.48–1.82× | [VXGI](examples/example-vxgi/scene.bokki)<br>[SVOGI](examples/example-svogi/scene.bokki)<br>[SDFGI](examples/example-sdfgi/scene.bokki)<br>[Probes](examples/example-probe-gi/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-smoke/index.html?lang=ja"><img src="docs/screenshots/smoke.png" width="144" alt="3D流体・煙"></a> | [▶ 3D流体・煙](https://multteog.github.io/cupbokki/example-smoke/index.html?lang=ja) | 圧力補正した3D速度場で煙の発生源を移動 | 1.29–1.36× | [bokki](examples/example-smoke/scene.bokki) |

## サンプルの実測値

### [▶ 動的メッシュのボクセル化](https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=ja)

回転するメッシュをドラッグし、三角形数と断面の深さを変えられます。**3 方式を比較**を押すとワーカー内で同じ回転を計測します。毎フレーム 128³ 格子をクリアし、三角形を変換して交差したセルを記録します。SIMD で三角形 4 枚の座標変換と格子範囲の計算をまとめて行います。交差判定が必要なセルでは、各辺の YZ・ZX・XY 平面への投影を並列に調べます。同じワードへの書き込みが重なるため、ビットは順に更新します。

| 三角形数 | JS | Wasm | Wasm SIMD |
| ---: | ---: | ---: | ---: |
| 32,768 | 4.899 / 0.24 | 3.085 / 0.38 | 2.532 / 0.47 |
| 65,536 | 5.409 / 0.44 | 3.106 / 0.76 | 2.262 / 1.04 |
| 131,072 | 7.922 / 0.60 | 4.253 / 1.11 | 2.886 / 1.63 |
| 262,144 | 11.710 / 0.81 | 5.966 / 1.58 | 3.348 / 2.82 |
| 524,288 | 18.553 / 1.02 | 8.928 / 2.11 | 4.351 / 4.34 |

三角形 524,288 枚では、SIMD の 1 秒あたりの処理枚数は通常の Wasm の **2.05 倍**です。上の一覧の倍率は JS と通常の Wasm を比較した値です。

各欄は **時間 (ms) / 実効入力スループット (GB/s)** です。三角形あたり 36 バイトを計算時間で割った値で、作業領域へのアクセスを含まず、物理 RAM 帯域幅とは異なります。[計測コード](examples/tools/mesh-voxels.js)は実行順を変え、毎回格子の一致を確認します。12 回の予備実行後に 50 回測定した中央値で、メッシュ生成と描画は除外します。 Windows x64 · Ryzen AI Max+ 395 · Node.js 26.12.1 · [測定データ](docs/mesh-voxels.json)

レイトレーシングとパストレーシングでは、球や光源をドラッグすると反射と影がリアルタイムで変わります。背景のドラッグで回転、Shift + ドラッグで移動、ホイールまたはピンチでズームできます。ダブルクリックか `Home` で視点が戻り、**シーンをリセット**で球と光源も元に戻ります。
**都市のカリング**では左右のドラッグで回転し、上下で前後に移動します。ミニマップで視野と表示・遮蔽・視野外の建物を確認し、視錐台・遮蔽・裏面の判定を個別に切り替えられます。

**4 つの GI サンプル**では光源や箱をドラッグすると、影と一度の拡散反射が移動中も更新されます。背景のドラッグまたは Shift＋ドラッグで回転、ホイールでズーム、ダブルクリックで視点をリセットできます。床の直接光は 160×160、間接光は既定で 32×32 です。柔らかい影は近似です。SVOGI、SDFGI、プローブの占有判定はボクセル単位です。

**箱を動かす場合の性能 · GI 解像度 32**

下の一覧の倍率は物体が静止した状態での値です。別の[移動ベンチマーク](examples/tools/lighting-motion.js)には箱の移動、ボクセルの再構築、可視性と照明の更新を含みます。Wasm の時間には共通の JS 処理も含みます。Node.js で 50 回の予備実行後に 200 回測定した中央値です。最終列は [Chromium](tests/browser/lighting.mjs) で 15 回の予備実行後に 60 フレームを別途測定した中央値で、960×540 の描画とピクセル読み出しを含みます。

| GI | Wasm 計算 | JS 計算 | Chromium フレーム |
| --- | ---: | ---: | ---: |
| VXGI | 0.3540 ms | 0.4515 ms | 8.75 ms |
| SVOGI | 0.988 ms | 1.262 ms | 9.1 ms |
| SDFGI | 3.082 ms | 3.137 ms | 11.5 ms |
| Voxel probes | 0.341 ms | 0.482 ms | 8.0 ms |

[VXGI の結果](examples/tools/vxgi-motion.js)は 6 回の中央値です。

### RGBA テストパターンのガウスぼかし

単位はフレームあたりのミリ秒です。

| 解像度 | JS | Wasm スカラー | Wasm SIMD | スカラー ÷ SIMD |
| --- | ---: | ---: | ---: | ---: |
| 1280 × 720 | 14.171 | 5.548 | 1.151 | 4.82× |
| 1920 × 1080 | 46.164 | 12.544 | 3.279 | 3.83× |
| 3840 × 2160 | 185.033 | 50.385 | 13.342 | 3.78× |

Windows x64、Node.js 26.12.1 の標準ビルドで画面表示を除いて計測しました。12 フレームのウォームアップ後に 25 フレームを計測し、各回の中央値を 5 回分集計した中央値です。別のソーベルフィルターではぼかしの計算を省き、720p での SIMD 処理時間が 1.333 ms になりました。

この端末で測定 · [Wasm スカラー](https://multteog.github.io/cupbokki/example-image/?lang=ja&bench=1&variant=scalar) · [Wasm SIMD](https://multteog.github.io/cupbokki/example-image/?lang=ja&bench=1&variant=simd)

### 既定ビルドの実行時間

| 3D 物理 · 剛体 4,000 個 | 2D 経路探索 · ナビゲーションメッシュ |
| :---: | :---: |
| [![3D 物理 · 剛体 4,000 個](docs/screenshots/physics-3d.png)](https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=ja) | [![2D 経路探索 · ナビゲーションメッシュ](docs/screenshots/pathfinding-2d.png)](https://multteog.github.io/cupbokki/example-pathfinding-2d/index.html?lang=ja&variant=mesh) |

| サンプル | 1 ステップの処理量 | Wasm サイズ（バイト） | 中央値 | 95 パーセンタイル |
| --- | ---: | ---: | ---: | ---: |
| [2D 流体](examples/example-fluid-2d/scene.bokki) | 粒子 16,000 個 | 6,568 | 4.060 ms | 4.278 ms |
| [3D クロス](examples/example-cloth-3d/scene.bokki) | 粒子 16,384 個 | 8,766 | 0.941 ms | 0.955 ms |
| [3D 物理](examples/example-physics-3d/scene.bokki) | 剛体 4,000 個 | 19,664 | 2.077 ms | 2.885 ms |
| [2D 経路探索](examples/example-pathfinding-2d/scene.bokki) | 経路検索 512 件 | 18,035 | 9.068 ms | 10.322 ms |

AMD Ryzen AI Max+ 395、Windows x64、Node.js 26.12.1 での 1 回の測定結果です。シード値を 1 に固定し、50 ステップのウォームアップ後に 200 ステップを計測しました。時間は初期化と描画を除いた 1 ステップあたりの値で、実行環境によって変わります。[測定データ](docs/benchmarks.json)

<details>
<summary>測定を再現する</summary>

ルートでサンプルをビルドし、ベンチマークを実行するか、[127.0.0.1:8377](http://127.0.0.1:8377/?lang=ja) でサンプルを開いてください。macOS と Linux では先に `export CUPBOKKI="$PWD/cupbokki"` を実行します。

```sh
node examples/tools/build.js
node examples/tools/bench_wasm.js
node examples/tools/serve.js
```

</details>

### 配布前の確認

配布版 `v0.1.0-rc.2` では `--safe`、`--opt-report`、実験的な `--optimize 2` が使えます。`cupbokki --version` で実行中のバージョンを確認できます。

`--safe` は配列とスライスの範囲、null アクセス、添字計算時のアドレスのオーバーフローを検査します。違反すると実行時にトラップします。生ポインターは長さを持ちません。外部バッファはホスト側で長さを確認してスライスで渡してください。

`--opt-report` はループごとの最適化結果と除外理由を JSON で 1 行ずつ出力します。CI ではコンパイル時間と Wasm 実行時間を追跡し、Chromium、Firefox、WebKit でサンプルを実行します。Linux と Windows の実行ファイルはバージョンと SHA-256 を確認してからまとめます。macOS の実機検証は別途実施します。[互換性と検証範囲](docs/deployment.md)

```sh
cupbokki kernel.bokki --safe --validate
cupbokki kernel.bokki --safe --optimize 2 --opt-report --validate > loops.jsonl
```

### 実験的なループ最適化

`cupbokki kernel.bokki --optimize 2 --validate` を実行すると、ループ不変式の移動と配列演算の自動ベクトル化が有効になります。SIMD 命令を生成した場合は対応する実行環境が必要です。既定値は 1 です。

## WebGL2 による滑らかな陰影

隣り合う三角形の共有頂点で法線と色を補間します。下の地形と布のサンプルは同じ照明モデルを使っています。

[![3D 地形](docs/screenshots/terrain-3d.png)](https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=ja)

ヘッドレス Chrome の SwiftShader で 880 × 504 の画面を描画したときの中央値は、布が **15.65 ms**、物理が **90.29 ms** でした。5 フレームのウォームアップ後に 30 フレームを計測し、同期時間を含め、シミュレーション時間を除外しました。 [描画データ](docs/render-benchmarks.json)

## 言語とツールの特徴

- **キーワードは 10 個。** 静的型付けの関数、構造体、ポインタ、配列ビューを利用できます。数値の型変換は明示的に記述します。
- **SIMD とメモリ管理。** 128 ビットベクトルで計算できます。メモリは `heap` で一括解放するか、`allocator` で個別に解放できます。標準モジュールは実行ファイルに組み込まれています。
- **2 つの入力形式。** `.wat` を直接アセンブルでき、bokki が生成した命令も確認できます。`--jobs` で並列度を変えても出力はバイト単位で一致します。
- **開発ツール。** [簡易リファレンス](docs/reference.txt)に構文と API をまとめています。`./cupbokki speed.bokki --check --diagnostics json` はファイルを作成せず、診断結果を JSON で標準エラー出力に書き出します。

<details>
<summary>ソースからビルドする</summary>

リポジトリのルートで **Go 1.27 以降**を使ってビルドします。

[CI](.github/workflows/verify.yml) は Linux と Windows で `CGO_ENABLED=0` に設定してテストします。[macOS のテスト](.github/workflows/macos.yml)は別に実行し、対象のアーキテクチャで検証したファイルだけを[リリース](https://github.com/multteog/cupbokki/releases/tag/v0.1.0-rc.2)に追加します。

```sh
go build ./command/cupbokki
```

CLI をインストールするには次のコマンドを実行します。

```sh
go install github.com/multteog/cupbokki/command/cupbokki@v0.1.0-rc.2
```

</details>

## テストと参考資料

[関数 2,000 個の WAT ベンチマーク](internal/wat/benchmark_test.go)では、アセンブルが **4.91 ms**、テキスト出力が **3.29 ms** でした。Go 1.27.5、GOMAXPROCS=32 で各 100 回の平均時間を 9 回分集計した中央値です。

[サイズ回帰テスト](tests/size_corpus/)の 13 プログラムの出力は合計 **30,688 バイト**です。[WebAssembly 公式テストスイート](tests/specification/README.md)から選んだ 155 ファイルの **54,099 コマンド**がすべて合格しました。再現には Node.js と指定のテストスイートが必要です。

[サンプルの検証](tests/quality/examples.mjs)では 50 ケースをそれぞれ 2 種類の入力サイズで実行し、出力された状態、描画要素数、出力バッファを比較します。保存状態に含まれない地形メッシュや光線が当たった三角形の ID も確認します。

```sh
go test -count=1 ./...
```

[標準ライブラリ](docs/standard-library.md) · [JavaScript 連携](docs/javascript-host.md) · [C からの移植](docs/porting-from-c.md) · [診断コード](docs/diagnostics.md)

**0.1.0-rc.2 · 正式リリース前** · [MIT](LICENSE) © 2026 multteog · [第三者の著作権表示](THIRD_PARTY_NOTICES.md)
