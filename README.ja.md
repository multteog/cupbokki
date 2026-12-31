<div align="center">

<img src="examples/paper-cup.svg" width="116" height="116" alt="CUPBOKKI">

[English](README.md) &nbsp; · &nbsp; [한국어](README.ko.md) &nbsp; · &nbsp; **日本語** &nbsp; · &nbsp; [简体中文](README.zh-CN.md)

# CUPBOKKI

**実行ファイルひとつで WebAssembly を生成できます。**<br>CUPBOKKI は **bokki スクリプト** または **WAT** を `.wasm` ファイルに変換します。

[ダウンロード](#ダウンロード) · [サンプル集](https://multteog.github.io/cupbokki/?lang=ja) · [測定結果](#サンプルの実行時間) · [言語仕様](docs/language.md) · [CLI と Go API](docs/command-line.md)

<a href="https://multteog.github.io/cupbokki/example-voxel-ao/index.html?lang=ja"><img src="docs/screenshots/voxel-ao.png" width="31%" alt="ボクセルを使った環境遮蔽"></a>&nbsp; <a href="https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=ja"><img src="docs/screenshots/rasterizer.png" width="31%" alt="CPU による照明と反射"></a>&nbsp; <a href="https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=ja"><img src="docs/screenshots/fluid-2d.png" width="31%" alt="2D 流体"></a>

</div>

専用のビルド環境を用意せず、手軽に Wasm を作れるようにすることが目的です。Wasm の実行速度を上げることが主目的ではありません。サンプルの倍率は JavaScript 版と WebAssembly 版の実行時間を比較した値です。

## ダウンロード

標準モジュールは実行ファイルに含まれています。Wasm の生成に Go、C コンパイラ、Node.js は不要です。以下では JavaScript の例を端末で実行するときに Node.js を使います。

| OS | 実行ファイル |
| --- | --- |
| Windows x64 | [cupbokki.exe](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.7/cupbokki.exe) |
| Linux x64 | [cupbokki](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.7/cupbokki) |
| macOS Apple Silicon (ARM64) | [cupbokki-macos-arm64](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.7/cupbokki-macos-arm64) · [SHA-256](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.7/cupbokki-macos-arm64.sha256) |
| macOS Intel | [cupbokki-macos-amd64](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.7/cupbokki-macos-amd64) · [SHA-256](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.7/cupbokki-macos-amd64.sha256) |
| Linux ARM64 | [cupbokki-linux-arm64](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.7/cupbokki-linux-arm64) |

[v0.1.0-rc.7](https://github.com/multteog/cupbokki/releases/tag/v0.1.0-rc.7) · [SHA-256](https://github.com/multteog/cupbokki/releases/download/v0.1.0-rc.7/SHA256SUMS)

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
<summary>Node.js で結果を確認する</summary>

同じフォルダに次のコードを `check.mjs` として保存し、`node check.mjs` を実行すると `5` が表示されます。

```js
import { readFileSync } from 'node:fs';
const bytes = readFileSync('speed.wasm');
const instance = new WebAssembly.Instance(new WebAssembly.Module(bytes));
console.log(instance.exports.speed(3, 4));
```

</details>

### JavaScript から呼び出す

コンパイルコマンドに `--js` を付けると `speed.mjs` も生成されます。`speed.wasm` と同じフォルダに置き、以下を `run.mjs` として保存します。`node run.mjs` を実行すると `5` が表示されます。

```js
import createSpeed from './speed.mjs';
const math = await createSpeed();
console.log(math.speed(3, 4));
```

型宣言も必要な場合は `--typescript` を使います。開発時は `--watch --debug --js` で変更の影響を受けるモジュールを再ビルドし、対応する Wasm トラップのソース位置を確認できます。 [バインディング](docs/javascript-host.md#generated-bindings) · [互換性](docs/compatibility.md)

## サンプル 24 本

**[サンプル集 ↗](https://multteog.github.io/cupbokki/?lang=ja)** · カテゴリで絞り込むか名前で検索して、プレビューを選ぶとブラウザーで実行できます。

**[CPU による照明と反射](https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=ja)** · サンゴ色の球をドラッグして移動し、背景をドラッグして視点を回転します。各効果は 0 で無効になります。**実測 JS / Wasm** は現在の設定で各エンジンをワーカー上で 4 回ずつ実行します。各エンジンが 2 回ずつ先に実行され、時間の中央値と倍率が表示されます。≈ は直近の変更前の値です。リアルタイム比較を切ると計測分の CPU 負荷がなくなります。

4 つの効果をすべて有効にした 256 × 256 のシーンで、CPU の 1 ステップの中央値は JS が 10.28 ms、Wasm が 9.30 ms です。モジュールは 7,974 バイトです。床の反射では走査線ごとに深度の範囲を共有します。両者の差は小さく、ブラウザーや負荷によって順位が変わることがあります。

**[ボクセルを使った環境遮蔽](https://multteog.github.io/cupbokki/example-voxel-ao/index.html?lang=ja)** · サンゴ色の球をドラッグし、環境遮蔽（AO）、直接光、合成照明を切り替えられます。CPU は各ステップで 128³ の格子を更新し、環境光の 32、64、128 方向と光源の 16 方向を調べます。初期化と WebGL2 描画は計測に含みません。

### JS と Wasm の実行時間の読み方

**JS ÷ Wasm** は、同じ処理を 1 ステップ実行したときの JS の所要時間を Wasm の所要時間で割った値です。**2 倍**なら Wasm 版の所要時間は半分です。**1 倍未満**なら JS 版の方が短時間で処理を終えています。

この倍率は各サンプルの JavaScript 版と WebAssembly 版の実行時間の差を示します。**CUPBOKKI のコンパイル速度や最適化による高速化率を示すものではありません。** アルゴリズム、メモリ配置、入力サイズ、実行エンジンによって結果は変わります。

**B** で実装を切り替え、倍率をクリックすると切り替えずに比較できます。この簡易計測は選んだ入力サイズと既定のシーンを使い、描画と手動編集を除きます。表は Node.js での測定結果です。

<details>
<summary>測定条件とばらつき</summary>

[一覧の測定データ](examples/results.json)は Windows x64 · Ryzen AI Max+ 395 · Node.js 26.12.1 で 24 例、40 構成、120 入力条件を計測したものです。シード 1 で 18 ステップ予備実行し、30 ステップ計測する試行を 5 回行いました。JS と Wasm の実行順を交互に変え、描画は除いています。

各回の JS 時間の中央値を Wasm 時間の中央値で割り、5 回分の倍率の中央値を求めました。表には既定モードの入力サイズ 3 種類での範囲を示します。同じ入力でのばらつきはギャラリーの **詳細** にある **試行間の倍率の範囲** で確認できます。120 条件で倍率の相対範囲（最大値と最小値の差を中央値で割った値）の中央値は 2.29% で、12 条件では 10% を超えました。ブラウザーの B キーは別の簡易計測です。 各試行の直前の CPU 使用率は 12% 以下でした。測定処理を含めた使用率は 15 条件で少なくとも 1 回は 12% を超えました。小さな差にはその影響が含まれる可能性があります。

</details>

| プレビュー | 実行 | 見どころ | JS ÷ Wasm（時間） | ソース |
| :---: | --- | --- | ---: | :---: |
| <a href="https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=ja"><img src="docs/screenshots/crowd-2d.png" width="144" alt="2D 群衆の経路探索"></a> | [▶ 2D 群衆の経路探索](https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=ja) | 目的地を指定すると、群衆がオレンジ色の道を通りながら互いを避けます。 | 1.90–1.94× | [bokki](examples/example-crowd-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=ja"><img src="docs/screenshots/fluid-2d.png" width="144" alt="2D 流体"></a> | [▶ 2D 流体](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=ja) | 粒子 16,000 個で表現する波 | 6.01–6.63× | [bokki](examples/example-fluid-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=ja"><img src="docs/screenshots/physics-2d.png" width="144" alt="2D 物理"></a> | [▶ 2D 物理](https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=ja) | 剛体 10,000 個の衝突 | 2.54–2.71× | [bokki](examples/example-physics-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=ja"><img src="docs/screenshots/raycasting-2d.png" width="144" alt="2D 光と影"></a> | [▶ 2D 光と影](https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=ja) | 光線 65,536 本で描く影の輪郭 | 2.48–2.55× | [bokki](examples/example-raycasting-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-hills-3d/index.html?lang=ja"><img src="docs/screenshots/hills-3d.png" width="144" alt="3D 丘陵の経路探索"></a> | [▶ 3D 丘陵の経路探索](https://multteog.github.io/cupbokki/example-hills-3d/index.html?lang=ja) | 歩行者が斜面を進み、道の上を鳥の群れが飛びます。 | 1.76–1.82× | [bokki](examples/example-hills-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=ja"><img src="docs/screenshots/cloth-3d.png" width="144" alt="3D クロス"></a> | [▶ 3D クロス](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=ja) | 風や張力、球との衝突 | 5.48–5.60× | [bokki](examples/example-cloth-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=ja"><img src="docs/screenshots/physics-3d.png" width="144" alt="3D 物理"></a> | [▶ 3D 物理](https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=ja) | 球と箱 4,000 個の落下と積み重なり | 1.98–2.22× | [bokki](examples/example-physics-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=ja"><img src="docs/screenshots/raycasting-3d.png" width="144" alt="3D レイトレーシング"></a> | [▶ 3D レイトレーシング](https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=ja) | CPU で描く動く物体と影 | 3.73–4.36× | [bokki](examples/example-raycasting-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-culling/index.html?lang=ja"><img src="docs/screenshots/culling.png" width="144" alt="都市のカリング"></a> | [▶ 都市のカリング](https://multteog.github.io/cupbokki/example-culling/index.html?lang=ja) | 視野角を変えてミニマップで建物の可視性を確認 | 1.09–1.11× | [bokki](examples/example-culling/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=ja"><img src="docs/screenshots/pathtracing.png" width="144" alt="レイ・パストレーシング"></a> | [▶ レイ・パストレーシング](https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=ja) | 球や光源をドラッグすると反射が変化し、離すと間接光が収束します。 | 3.25–3.29× | [bokki](examples/example-pathtracing/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-sdfgi/index.html?lang=ja"><img src="docs/screenshots/sdfgi.png" width="144" alt="SDFGI · 距離場"></a> | [▶ SDFGI · 距離場](https://multteog.github.io/cupbokki/example-sdfgi/index.html?lang=ja) | 表面までの距離に応じて光線の歩幅を調整 | 1.87–2.09× | [bokki](examples/example-sdfgi/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-voxel-ao/index.html?lang=ja"><img src="docs/screenshots/voxel-ao.png" width="144" alt="ボクセルを使った環境遮蔽"></a> | [▶ ボクセルを使った環境遮蔽](https://multteog.github.io/cupbokki/example-voxel-ao/index.html?lang=ja) | 球を動かして接触部の陰影と柔らかな影を観察 | 1.32–1.40× | [bokki](examples/example-voxel-ao/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=ja"><img src="docs/screenshots/mesh-voxels.png" width="144" alt="動的メッシュのボクセル化"></a> | [▶ 動的メッシュのボクセル化](https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=ja) | メッシュを動かし 128³ 格子の断面を確認 | 1.58–1.87× | [bokki](examples/example-mesh-voxels/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=ja"><img src="docs/screenshots/rasterizer.png" width="144" alt="CPU による照明と反射"></a> | [▶ CPU による照明と反射](https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=ja) | ボリュームフォグ、鏡の多重反射、床のスクリーンスペース反射（SSR）、ワックスの表面下散乱 | 1.08–1.10× | [bokki](examples/example-rasterizer/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=ja"><img src="docs/screenshots/terrain-3d.png" width="144" alt="3D 地形"></a> | [▶ 3D 地形](https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=ja) | フラクタルノイズから滑らかな地形を生成 | 2.60–2.78× | [bokki](examples/example-terrain-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-voxels/index.html?lang=ja"><img src="docs/screenshots/voxels.png" width="144" alt="ボクセル地形"></a> | [▶ ボクセル地形](https://multteog.github.io/cupbokki/example-voxels/index.html?lang=ja) | 地形の高さを変えて露出面を抽出 | 1.41–1.43× | [bokki](examples/example-voxels/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-smoke/index.html?lang=ja"><img src="docs/screenshots/smoke.png" width="144" alt="3D流体・煙"></a> | [▶ 3D流体・煙](https://multteog.github.io/cupbokki/example-smoke/index.html?lang=ja) | 圧力補正した3D速度場で煙の発生源を移動 | 1.79–1.99× | [bokki](examples/example-smoke/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-image/index.html?lang=ja"><img src="docs/screenshots/image.png" width="144" alt="画像フィルター"></a> | [▶ 画像フィルター](https://multteog.github.io/cupbokki/example-image/index.html?lang=ja) | 写真をドロップしてドラッグで3×3フィルターを比較 | 2.55–2.57× | [bokki](examples/example-image/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fractal/index.html?lang=ja"><img src="docs/screenshots/fractal.png" width="144" alt="マンデルブロとジュリア"></a> | [▶ マンデルブロとジュリア](https://multteog.github.io/cupbokki/example-fractal/index.html?lang=ja) | ドラッグとズームで発散時間フラクタルを探索 | 1.01–1.04× | [bokki](examples/example-fractal/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-reaction/index.html?lang=ja"><img src="docs/screenshots/reaction.png" width="144" alt="反応拡散"></a> | [▶ 反応拡散](https://multteog.github.io/cupbokki/example-reaction/index.html?lang=ja) | 物質を描き足して供給率と減衰率を調整 | 1.66–1.75× | [bokki](examples/example-reaction/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-neural/index.html?lang=ja"><img src="docs/screenshots/neural.png" width="144" alt="ニューラル分類器"></a> | [▶ ニューラル分類器](https://multteog.github.io/cupbokki/example-neural/index.html?lang=ja) | ラベル付きの点を追加し決定境界の学習を観察 | 1.23–1.23× | [bokki](examples/example-neural/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fft/index.html?lang=ja"><img src="docs/screenshots/fft.png" width="144" alt="音声スペクトル · FFT"></a> | [▶ 音声スペクトル · FFT](https://multteog.github.io/cupbokki/example-fft/index.html?lang=ja) | 信号周波数を変えて基数2 FFTのピークを確認 | 2.08–2.71× | [bokki](examples/example-fft/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-compression/index.html?lang=ja"><img src="docs/screenshots/compression.png" width="144" alt="バイト圧縮"></a> | [▶ バイト圧縮](https://multteog.github.io/cupbokki/example-compression/index.html?lang=ja) | 入力パターンごとに連長圧縮とLZ参照を比較 | 1.36–1.38× | [bokki](examples/example-compression/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-sorting/index.html?lang=ja"><img src="docs/screenshots/sorting.png" width="144" alt="整数ソート"></a> | [▶ 整数ソート](https://multteog.github.io/cupbokki/example-sorting/index.html?lang=ja) | 入力分布を変えて基数ソートとマージソートを比較 | 1.13–1.52× | [bokki](examples/example-sorting/scene.bokki) |

### シーンの操作

- **レイ・パストレーシング** · 球や光源をドラッグすると反射が変化し、離すと間接光が収束します。 背景ドラッグで回転、Shift とドラッグで移動、ホイールで拡大縮小できます。
- **都市のカリング**では左右のドラッグで回転し、上下で前後に移動します。ミニマップで視野と表示・遮蔽・視野外の建物を確認し、視錐台・遮蔽・裏面の判定を個別に切り替えられます。
- **SDFGI** では光源や箱をドラッグできます。箱が動くと距離場を再構築し、影と 1 回反射した間接光を更新します。

## サンプルの実行時間

[コンパイル時間と出力サイズ](#コンパイル時間と出力サイズ) · [安全性チェックと最適化オプション](#安全性チェックと最適化オプション)

メッシュと画像処理の SIMD コードは手書きです。**スカラー ÷ SIMD** は同じ設定でビルドした 2 つの Wasm 実装の実行時間の比です。自動ベクトル化の効果は測定していません。

### [▶ 動的メッシュのボクセル化](https://multteog.github.io/cupbokki/example-mesh-voxels/index.html?lang=ja)

メッシュと断面を動かし、**3 方式を比較**を押します。どの方式も 128³ 格子で頂点のセルを先に記録し、覆われた範囲の走査を省き、最後にビット数を数えます。SIMD は三角形 4 枚ずつを変換し、同じ交差式を YZ・ZX・XY 平面で並列に評価します。

| 三角形数 | JS | Wasm | Wasm SIMD |
| ---: | ---: | ---: | ---: |
| 32,768 | 4.720 / 0.25 | 2.555 / 0.46 | 2.335 / 0.51 |
| 65,536 | 5.115 / 0.46 | 2.701 / 0.87 | 2.346 / 1.01 |
| 131,072 | 6.599 / 0.72 | 3.596 / 1.31 | 2.913 / 1.62 |
| 262,144 | 8.251 / 1.14 | 4.954 / 1.90 | 3.444 / 2.74 |
| 524,288 | 12.352 / 1.53 | 7.812 / 2.42 | 4.809 / 3.92 |

通常の Wasm の時間を SIMD の時間で割った値は **1.09–1.63×** です。一覧では JS と通常の Wasm を比較しています。 両方の処理が 5,015 バイトのモジュールを共有します。SIMD は格子の走査が必要な三角形の座標だけをベクトルから取り出します。

各欄は **時間 (ms) / 実効入力スループット (GB/s)** です。三角形当たり入力 36 バイトのみを数え、作業領域へのアクセスや物理 RAM 帯域幅は測定しません。[計測コード](examples/tools/mesh-voxels.js)は全 6 通りの実行順を巡回し、毎回格子の一致を確認します。メッシュ生成と描画を除き、予備実行 30 回、計測 60 回を 5 セット行い、各中央値の中央値を示します。[データ](docs/mesh-voxels.json)

三角形 524,288 個での SIMD の試行別中央値は 4.771–4.950 ms、同じ試行での通常の Wasm ÷ SIMD は 1.61–1.63× でした。

### RGBA テストパターンのガウスぼかし

単位はフレームあたりのミリ秒です。

| 解像度 | JS | Wasm スカラー | Wasm SIMD | スカラー ÷ SIMD |
| --- | ---: | ---: | ---: | ---: |
| 1280 × 720 | 22.177 | 6.039 | 1.595 | 3.76× |
| 1920 × 1080 | 34.820 | 13.562 | 3.567 | 3.81× |
| 3840 × 2160 | 130.987 | 51.717 | 13.587 | 3.86× |

[3 エンジンの計測](docs/image-benchmark.json)は標準ビルドで描画を除き、予備実行 18 フレーム、計測 30 フレームを 5 回繰り返しました。試行ごとの時間の中央値と倍率をそれぞれ中央値で示します。

この端末で測定 · [Wasm スカラー](https://multteog.github.io/cupbokki/example-image/?lang=ja&bench=1&variant=scalar) · [Wasm SIMD](https://multteog.github.io/cupbokki/example-image/?lang=ja&bench=1&variant=simd)

### SDFGI で物体を動かす場合

上の一覧の倍率は物体が静止した状態での値です。別の[移動ベンチマーク](examples/tools/lighting-motion.js)には箱の移動、ボクセルの再構築、可視性と照明の更新を含みます。Wasm の時間には共通の JS 処理も含みます。[Node.js の結果](docs/lighting-motion.json)は予備実行 50 回、計測 200 回を 5 セット行った各中央値の中央値です。最終列は [Chromium](tests/browser/lighting.mjs) で 15 回の予備実行後に 60 フレームを別途測定した中央値で、960×540 の描画とピクセル読み出しを含みます。

| GI | Wasm 計算 | JS 計算 | Chromium フレーム |
| --- | ---: | ---: | ---: |
| SDFGI | 1.819 ms | 1.856 ms | 6.90 ms |

### 既定設定で生成した Wasm のステップ実行時間

| サンプル | 1 ステップの処理量 | Wasm サイズ（バイト） | 中央値 | 95 パーセンタイル |
| --- | ---: | ---: | ---: | ---: |
| [2D 流体](examples/example-fluid-2d/scene.bokki) | 粒子 16,000 個 | 6,528 | 4.270 ms | 4.567 ms |
| [3D クロス](examples/example-cloth-3d/scene.bokki) | 粒子 16,384 個 | 8,762 | 1.024 ms | 1.113 ms |
| [3D 物理](examples/example-physics-3d/scene.bokki) | 剛体 4,000 個 | 19,432 | 2.242 ms | 3.183 ms |
| [2D 群衆の経路探索](examples/example-crowd-2d/scene.bokki) | 20,000 人 | 17,376 | 5.480 ms | 7.562 ms |

シード 1 で予備実行 50 回、計測 200 回を 5 セット行い、各列に該当する統計量の中央値を示します。初期化と描画は除きます。[データ](docs/benchmarks.json)

<details>
<summary>連続実行とメモリ使用量</summary>

群衆移動、物理、レイキャスティングの 18 モードを[各 600 ステップ検証](tests/quality/game-stability.mjs)し、198 箇所すべてでレベル 1 と 2 の結果が一致しました。群衆移動と丘陵地の経路探索の 6 モードでは、レベル 1 で保存した状態をレベル 2 で再開しても結果が一致しました。Wasm の線形メモリは初期サイズを維持しました。中規模入力とシード 37 を使用し、描画時間を除いたところ、レベル 2 のステップ当たりの CPU 時間の 95 パーセンタイルが 16.67 ms を超えたのは 4 モードでした。

</details>

<details>
<summary>サンプルの実行時間を再測定する</summary>

ルートでサンプルをビルドし、ベンチマークを実行するか、[127.0.0.1:8377](http://127.0.0.1:8377/?lang=ja) でサンプルを開いてください。macOS と Linux では先に `export CUPBOKKI="$PWD/cupbokki"` を実行します。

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

## コンパイル時間と出力サイズ

サンプル 24 本すべてのコンパイルと検証にかかった時間と出力サイズです。サンプルの実行時間は含みません。

| 設定 | コンパイルと検証 | Wasm バイト数 | gzip バイト数 |
| --- | ---: | ---: | ---: |
| サンプルの既定設定 | 21.47 ms | 150,315 | 69,871 |
| レベル 2 | 28.62 ms | 147,814 | 70,743 |
| レベル 2 + PGO | 28.96 ms | 147,797 | 71,002 |

Windows x64 · Ryzen AI Max+ 395、ワーカー 1 個でソースをメモリにキャッシュして測定しました。全体を 12 回ビルドした平均時間を 10 組分求め、その中央値を示しています。容量は 24 モジュールの合計で、最後の列は各ファイルを gzip レベル 9 で圧縮した値です。PGO は各モードの最小入力とシード 2 で 12 ステップずつ学習しました。学習とプロファイルの読み込み時間は除外しました。実行時間はサイズとは別に確認してください。 照明のサンプルでは PGO ビルドを除いて `--shrink` を使っています。

表の時間は同じプロセス内で繰り返しビルドした結果です。CLI を単発で実行すると、プロセスの起動とファイル入出力の時間もかかります。 [コンパイル時間の測定方法](docs/loop-benchmarks.md)

## 安全性チェックと最適化オプション

実行ファイルのバージョンは `cupbokki --version` で確認できます。以下のコマンドは **v0.1.0-rc.7** が対象です。

`--safe` は配列とスライスの範囲、null アクセス、添字計算時のアドレスのオーバーフローを検査します。違反すると実行時にトラップします。生ポインターは長さを持ちません。外部バッファはホスト側で長さを確認してスライスで渡してください。

```sh
cupbokki speed.bokki --safe --validate
cupbokki examples/example-compression/scene.bokki --optimize 2 --opt-report --validate > loops.jsonl
```

<details>
<summary>レベル 2 とプロファイルに基づく最適化</summary>

既定値はレベル 1 です。レベル 2 では分岐をまたぐ値の定義を追跡し（SSA）、メモリ範囲の重なりを調べ、ループ内の添字計算を再利用します。配列ループに加え、独立したスカラー演算の組もベクトル化できます（SLP）。SIMD 命令を含むモジュールには対応する実行環境が必要です。

[レベル 2 のループ最適化](docs/loop-benchmarks.md#inner-loops-branches-and-indexed-reads)は条件付き書き込み、間接参照、最大 4 本の出力配列に対応します。累積和では独立した項を並列に計算し、元の順番で加算できます。反復回数が少ない場合やメモリの重複や依存関係がある場合は、スカラー処理を使うことがあります。

**データ駆動の処理**では、テーブルや属性別の配列を線形メモリに置き、JavaScript から位置、件数、設定値を渡してまとめて処理します。[FFT](examples/example-fft/scene.bokki) は係数を連続配置し、レベル 2 を使います。[3D の煙](examples/example-smoke/scene.bokki) は内部セルを行単位で走査し、圧力の更新順序を保ちます。[メモリ配置とホスト連携](docs/data-oriented.md)

レベル 2 では構造体の各フィールドを SIMD レジスターに分けて処理し（SoA）、独立した二つの更新を別のループに分割したり、行列の走査順を入れ替えたりできます。ホスト側のメモリ配置は維持されます。`--opt-report` ではそれぞれ `soa`、`distributed`、`interchanged` と表示されます。[適用条件とテスト](docs/loop-benchmarks.md#layout-and-iteration-order)

`loops.jsonl` にはループごとの判定が記録されます。SLP と手書きの SIMD はループの自動ベクトル化件数に含まれません。[プロファイルに基づく最適化](docs/profile.md)では、`--profile-generate` で作成したモジュールを実行し、`--profile-use counts.json` で再ビルドします。関数の呼び出し回数とループ先頭の通過回数から、インライン化と分岐の配置を決めます。配布用モジュールにはカウンターが残りません。 [最適化の詳細](docs/loop-benchmarks.md)

</details>

## 言語とツールの特徴

- **bokki スクリプト。** 列挙型、`switch`、`for`、フィールド順の構造体初期化を利用できます。数値の型変換は明示します。
- **SIMD とメモリ管理。** 128 ビットベクトルで計算できます。メモリは `heap` で一括解放するか、`allocator` で個別に解放できます。標準モジュールは実行ファイルに組み込まれています。
- **2 つの入力形式。** `.wat` を直接アセンブルでき、bokki が生成した命令も確認できます。`--jobs` で並列度を変えても出力はバイト単位で一致します。
- **開発ツール。** [簡易リファレンス](docs/reference.txt)に構文と API をまとめています。`./cupbokki speed.bokki --check --diagnostics json` はファイルを作成せず、診断結果を JSON で標準エラー出力に書き出します。

<details>
<summary>ソースからビルドする</summary>

サンプルを再現するには Go 1.27 以降で `v0.1.0-rc.7` をビルドします。CI は `CGO_ENABLED=0` で実行します。

[CI](.github/workflows/verify.yml) は Linux と Windows で `CGO_ENABLED=0` に設定してテストします。[macOS のテスト](.github/workflows/macos.yml)は別に実行し、対象のアーキテクチャで検証したファイルだけを[リリース](https://github.com/multteog/cupbokki/releases/tag/v0.1.0-rc.7)に追加します。

```sh
go build ./command/cupbokki
```

Go でプレリリース版をインストールする場合は次のコマンドを使います。

```sh
go install github.com/multteog/cupbokki/command/cupbokki@v0.1.0-rc.7
```

</details>

## テストと参考資料

[サイズ回帰テスト](tests/size_corpus/)の 13 プログラムの出力は合計 **30,673 バイト**です。[WebAssembly 公式テストスイート](tests/specification/README.md)から選んだ 155 ファイルの **54,099 コマンド**がすべて合格しました。再現には Node.js と指定のテストスイートが必要です。

[サンプルの検証](tests/quality/examples.mjs)では 40 ケースをそれぞれ 2 種類の入力サイズで実行し、出力された状態、描画要素数、出力バッファを比較します。保存状態に含まれない地形メッシュや光線が当たった三角形の ID も確認します。

```sh
go test -count=1 ./...
```

[標準ライブラリ](docs/standard-library.md) · [JavaScript 連携](docs/javascript-host.md) · [C からの移植](docs/porting-from-c.md) · [診断コード](docs/diagnostics.md)

**0.1.0-rc.7 · 正式リリース前** · [MIT](LICENSE) © 2026 multteog · [第三者の著作権表示](THIRD_PARTY_NOTICES.md) · [プロジェクト一覧](https://multteog.github.io/?lang=ja) · [サイトのソース](https://github.com/multteog/multteog.github.io)
