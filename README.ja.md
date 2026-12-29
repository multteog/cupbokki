<div align="center">

<img src="examples/paper-cup.svg" width="116" height="116" alt="CUPBOKKI">

[English](README.md) &nbsp; · &nbsp; [한국어](README.ko.md) &nbsp; · &nbsp; **日本語** &nbsp; · &nbsp; [简体中文](README.zh-CN.md)

# CUPBOKKI

Web アプリの計算部分だけを WebAssembly に切り出すために作ったコンパイラです。<br>実行ファイルひとつで **bokki script** または **WAT** を `.wasm` に変換します。

[ダウンロード](#ダウンロード) · [25 のサンプル](https://multteog.github.io/cupbokki/?lang=ja) · [実測値](#サンプルの実測値) · [言語仕様](docs/language.md) · [CLI と Go API](docs/command-line.md)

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

## 25 のサンプル

| 2D 流体 · 粒子 16,000 個 | 3D クロス · 粒子 16,384 個 |
| :---: | :---: |
| [![2D 流体 · 粒子 16,000 個](docs/screenshots/fluid-2d.png)](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=ja) | [![3D クロス · 粒子 16,384 個](docs/screenshots/cloth-3d.png)](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=ja) |

流体を計算する Wasm モジュールは **6,568 バイト**、布の動きを計算するモジュールは **8,766 バイト**です。各モジュールが線形メモリに書き込んだ状態を、WebGL2 レンダラーが型付き配列で読み取ります。サイズはシミュレーション用モジュールのみの値です。

**[サンプル一覧を開く](https://multteog.github.io/cupbokki/?lang=ja)** · 画像またはタイトルを選ぶと、WebGL2 対応ブラウザでそのまま実行できます。インストールは不要です。

レイトレーシングとパストレーシングでは、球や光源をドラッグすると反射と影がリアルタイムで変わります。背景のドラッグで回転、Shift + ドラッグで移動、ホイールまたはピンチでズームできます。ダブルクリックか `Home` で視点が戻り、**シーンをリセット**で球と光源も元に戻ります。
ギャラリーの JS 比較には `v0.1.0-rc.2` を使用しました。 規模ごとに 50 回の予備実行後、同じ処理を 200 回測定しました。**JS ÷ Wasm** はステップ時間の中央値の比で、各行に規模別の最小値と最大値を示します。2× の場合、Wasm の計算時間は JS の半分です。画面表示は含みません。 [測定データ](examples/results.json)

| プレビュー | 実行 | 見どころ | JS ÷ Wasm | ソース |
| :---: | --- | --- | ---: | :---: |
| <a href="https://multteog.github.io/cupbokki/example-raytracing/index.html?lang=ja"><img src="docs/screenshots/raytracing.png" width="144" alt="レイトレーシング"></a> | [▶ レイトレーシング](https://multteog.github.io/cupbokki/example-raytracing/index.html?lang=ja) | 鏡面反射と柔らかな影 | 4.12–4.15× | [bokki](examples/example-raytracing/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=ja"><img src="docs/screenshots/pathtracing.png" width="144" alt="パストレーシング"></a> | [▶ パストレーシング](https://multteog.github.io/cupbokki/example-pathtracing/index.html?lang=ja) | 間接光による色移りとノイズの減少 | 2.24–2.27× | [bokki](examples/example-pathtracing/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=ja"><img src="docs/screenshots/fluid-2d.png" width="144" alt="2D 流体"></a> | [▶ 2D 流体](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=ja) | 粒子 16,000 個で表現する波 | 7.25–7.53× | [bokki](examples/example-fluid-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=ja"><img src="docs/screenshots/cloth-3d.png" width="144" alt="3D クロス"></a> | [▶ 3D クロス](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=ja) | 風や張力、球との衝突 | 5.09–5.38× | [bokki](examples/example-cloth-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=ja"><img src="docs/screenshots/physics-2d.png" width="144" alt="2D 物理"></a> | [▶ 2D 物理](https://multteog.github.io/cupbokki/example-physics-2d/index.html?lang=ja) | 剛体 10,000 個の衝突 | 2.75–2.88× | [bokki](examples/example-physics-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=ja"><img src="docs/screenshots/physics-3d.png" width="144" alt="3D 物理"></a> | [▶ 3D 物理](https://multteog.github.io/cupbokki/example-physics-3d/index.html?lang=ja) | 球と箱 4,000 個の落下と積み重なり | 2.92–3.36× | [bokki](examples/example-physics-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=ja"><img src="docs/screenshots/crowd-2d.png" width="144" alt="2D 群衆"></a> | [▶ 2D 群衆](https://multteog.github.io/cupbokki/example-crowd-2d/index.html?lang=ja) | 交差点ですれ違う 20,000 人 | 2.00–2.41× | [bokki](examples/example-crowd-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-crowd-3d/index.html?lang=ja"><img src="docs/screenshots/crowd-3d.png" width="144" alt="3D 群れ"></a> | [▶ 3D 群れ](https://multteog.github.io/cupbokki/example-crowd-3d/index.html?lang=ja) | 障害物や捕食者を避ける群れ | 4.17–4.93× | [bokki](examples/example-crowd-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-pathfinding-2d/index.html?lang=ja&amp;variant=mesh"><img src="docs/screenshots/pathfinding-2d.png" width="144" alt="2D 経路探索"></a> | [▶ 2D 経路探索](https://multteog.github.io/cupbokki/example-pathfinding-2d/index.html?lang=ja&variant=mesh) | 壁を描いてナビメッシュ上の経路を変更 | 1.15–1.17× | [bokki](examples/example-pathfinding-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-pathfinding-3d/index.html?lang=ja"><img src="docs/screenshots/pathfinding-3d.png" width="144" alt="3D 経路探索"></a> | [▶ 3D 経路探索](https://multteog.github.io/cupbokki/example-pathfinding-3d/index.html?lang=ja) | 起伏のある地形を横断する経路 | 1.15–1.20× | [bokki](examples/example-pathfinding-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=ja"><img src="docs/screenshots/raycasting-2d.png" width="144" alt="2D 光と影"></a> | [▶ 2D 光と影](https://multteog.github.io/cupbokki/example-raycasting-2d/index.html?lang=ja) | 光線 65,536 本で描く影の輪郭 | 2.60–2.65× | [bokki](examples/example-raycasting-2d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=ja"><img src="docs/screenshots/raycasting-3d.png" width="144" alt="3D レイトレーシング"></a> | [▶ 3D レイトレーシング](https://multteog.github.io/cupbokki/example-raycasting-3d/index.html?lang=ja) | CPU で描く動く物体と影 | 2.11–3.20× | [bokki](examples/example-raycasting-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=ja"><img src="docs/screenshots/terrain-3d.png" width="144" alt="3D 地形"></a> | [▶ 3D 地形](https://multteog.github.io/cupbokki/example-terrain-3d/index.html?lang=ja) | フラクタルノイズから滑らかな地形を生成 | 2.49–2.58× | [bokki](examples/example-terrain-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-template/index.html?lang=ja"><img src="docs/screenshots/template.png" width="144" alt="2D 重力"></a> | [▶ 2D 重力](https://multteog.github.io/cupbokki/example-template/index.html?lang=ja) | 粒子 2,000 個の重力相互作用を使った入門例 | 6.04–6.12× | [bokki](examples/example-template/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-template-3d/index.html?lang=ja"><img src="docs/screenshots/template-3d.png" width="144" alt="3D 立体"></a> | [▶ 3D 立体](https://multteog.github.io/cupbokki/example-template-3d/index.html?lang=ja) | 立体が跳ねる入門例 | 2.01–3.51× | [bokki](examples/example-template-3d/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-image/index.html?lang=ja"><img src="docs/screenshots/image.png" width="144" alt="画像フィルター"></a> | [▶ 画像フィルター](https://multteog.github.io/cupbokki/example-image/index.html?lang=ja) | 写真をドロップしてドラッグで3×3フィルターを比較 | 2.11–2.48× | [bokki](examples/example-image/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fractal/index.html?lang=ja"><img src="docs/screenshots/fractal.png" width="144" alt="マンデルブロとジュリア"></a> | [▶ マンデルブロとジュリア](https://multteog.github.io/cupbokki/example-fractal/index.html?lang=ja) | ドラッグとズームで発散時間フラクタルを探索 | 1.03–1.13× | [bokki](examples/example-fractal/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-reaction/index.html?lang=ja"><img src="docs/screenshots/reaction.png" width="144" alt="反応拡散"></a> | [▶ 反応拡散](https://multteog.github.io/cupbokki/example-reaction/index.html?lang=ja) | 物質を描き足して供給率と減衰率を調整 | 1.27–1.32× | [bokki](examples/example-reaction/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=ja"><img src="docs/screenshots/rasterizer.png" width="144" alt="ソフトウェアラスタライザー"></a> | [▶ ソフトウェアラスタライザー](https://multteog.github.io/cupbokki/example-rasterizer/index.html?lang=ja) | ドラッグでテクスチャとCPUシャドウマップ付きのメッシュを回転 | 1.01–1.16× | [bokki](examples/example-rasterizer/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-neural/index.html?lang=ja"><img src="docs/screenshots/neural.png" width="144" alt="ニューラル分類器"></a> | [▶ ニューラル分類器](https://multteog.github.io/cupbokki/example-neural/index.html?lang=ja) | ラベル付きの点を追加し決定境界の学習を観察 | 1.19–1.82× | [bokki](examples/example-neural/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-fft/index.html?lang=ja"><img src="docs/screenshots/fft.png" width="144" alt="音声スペクトル · FFT"></a> | [▶ 音声スペクトル · FFT](https://multteog.github.io/cupbokki/example-fft/index.html?lang=ja) | 信号周波数を変えて基数2 FFTのピークを確認 | 1.30–1.61× | [bokki](examples/example-fft/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-compression/index.html?lang=ja"><img src="docs/screenshots/compression.png" width="144" alt="バイト圧縮"></a> | [▶ バイト圧縮](https://multteog.github.io/cupbokki/example-compression/index.html?lang=ja) | 入力パターンごとに連長圧縮とLZ参照を比較 | 1.04–1.07× | [bokki](examples/example-compression/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-sorting/index.html?lang=ja"><img src="docs/screenshots/sorting.png" width="144" alt="整数ソート"></a> | [▶ 整数ソート](https://multteog.github.io/cupbokki/example-sorting/index.html?lang=ja) | 入力分布を変えて基数ソートとマージソートを比較 | 1.51–1.71× | [bokki](examples/example-sorting/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-voxels/index.html?lang=ja"><img src="docs/screenshots/voxels.png" width="144" alt="ボクセル地形"></a> | [▶ ボクセル地形](https://multteog.github.io/cupbokki/example-voxels/index.html?lang=ja) | 地形の高さを変えて露出面を抽出 | 1.20–1.24× | [bokki](examples/example-voxels/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-smoke/index.html?lang=ja"><img src="docs/screenshots/smoke.png" width="144" alt="3D流体・煙"></a> | [▶ 3D流体・煙](https://multteog.github.io/cupbokki/example-smoke/index.html?lang=ja) | 圧力補正した3D速度場で煙の発生源を移動 | 1.29–1.36× | [bokki](examples/example-smoke/scene.bokki) |

マンデルブロとボクセル地形は、10ステップごとに JS と Wasm の実行順を入れ替えて再測定しました。他の行は従来の測定値です。フラクタルの値はマンデルブロの初期画面での結果です。両エンジンとも主カージオイドと周期2の円の内部で反復を省き、座標が厳密に対称な行を再利用します。ボクセルは層ごとに生成します。Wasm は SIMD で隣接する2画素または2セルを同時に処理します。

### RGBA テストパターンのガウスぼかし

SIMD フィルターは 3×3 の領域のうち 2 列を保持し、画素ごとに新しい 1 列だけを読み込みます。両方の処理を含む Wasm モジュールは 1,506 → 1,369 バイトに縮小しました。gzip レベル 9 での圧縮後は 795 → 826 バイトに増えました。表は `0c4365f` と変更後の 1 フレームあたりの時間（ms）を比較したものです。最終列は変更後の時間で計算しました。

| 解像度 | JS | Wasm スカラー | Wasm SIMD | スカラー ÷ SIMD |
| --- | ---: | ---: | ---: | ---: |
| 1280 × 720 | 21.130 → 14.171 | 5.891 → 5.548 | 1.731 → 1.151 | 4.82× |
| 1920 × 1080 | 48.322 → 46.164 | 13.271 → 12.544 | 4.266 → 3.279 | 3.83× |
| 3840 × 2160 | 193.791 → 185.033 | 52.881 → 50.385 | 17.180 → 13.342 | 3.78× |

Windows x64、Node.js 26.12.1 の標準ビルドで画面表示を除いて計測しました。12 フレームのウォームアップ後に 25 フレームを計測し、各回の中央値を 5 回分集計した中央値です。別のソーベルフィルターではぼかしの計算を省き、720p での SIMD 処理時間が 3.179 → 1.333 ms になりました。

この端末で測定 · [Wasm スカラー](https://multteog.github.io/cupbokki/example-image/?lang=ja&bench=1&variant=scalar) · [Wasm SIMD](https://multteog.github.io/cupbokki/example-image/?lang=ja&bench=1&variant=simd)

追加した10例の測定には合成入力を使います。FFT は 48 kHz で標本化した2つの周波数を分析し、分類器は XOR データを学習します。読み込んだ写真は端末内で処理します。

## サンプルの実測値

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

### コンパイル時間と Wasm のサイズ

`0c4365f` から、コンパイラはローカル変数の命令をまとめる際にインライン化のコストも計算します。[Go API ベンチマーク](tests/examples_benchmark_test.go)で全 25 例をコンパイルして検証する時間は、`1270151` と比べて 47.605 → 44.932 ms でした。標準ビルドの出力は合計 169,346 バイトで、変更前とバイト単位で一致しました。Windows x64 でソースをメモリに読み込み、ワーカー 1 個で全例を 10 回ビルドした平均値を 11 回分集計した中央値です。

```sh
go test ./tests -run '^$' -bench BenchmarkCompileExamples -benchtime 10x -count 11
```

ソースからビルドしたコンパイラでは、`--shrink` でビット列を保ったまま `f64` 定数を短く表現できます。ループ外では同じビット列を繰り返す SIMD 定数をスカラー値と `splat` で表します。SIMD の変更前（`37d8413`）と比べて 25 モジュール中 11 個が小さくなり、14 個はバイト単位で同一でした。合計は 157,965 → 156,835 バイト（gzip レベル 9 で 77,385 → 77,370 バイト）、3D レイキャスティングは 10,351 → 10,186 バイトです。変更のあった 25 ケースの実行時間比は中央値 1.000 倍でした（変更前 ÷ 変更後、範囲 0.990～1.015 倍、ウォームアップ 50 ステップ、計測 200 ステップを 5 回）。標準設定ではすべて同一でした。

#### `3b24ea7` の整数比較

`x` が符号なし 32 ビット整数の場合、`x > 0` の分岐では `x` を直接判定します。比較結果を値として使う場合は 0 または 1 を返します。`51401bb` と比較すると、標準ビルドでは 25 個中 15 個が小さくなり、10 個はバイト単位で一致しました。合計は 170,219 → 169,978 バイト（gzip レベル 9 では 78,361 → 78,280 バイト）、`--shrink` では 160,386 → 160,173 バイトでした。変更のあった 31 条件で実行時間比の中央値はどちらも 1.000 倍でした。

#### `6fc5aed` での配列インデックスの再利用

複数の配列が同じインデックスを使う場合、バイトオフセットの計算を共有できます。両方を `--shrink` でビルドして `da05bc4` と比較すると、25 個中 13 個のモジュールが小さくなり、12 個はバイト単位で一致しました。

| サンプル 25 個の合計 | 変更前 | 変更後 |
| --- | ---: | ---: |
| Wasm（バイト） | 163,631 | 162,040 |
| gzip レベル 9（バイト） | 77,677 | 78,023 |

変更のあった 28 条件で実行時間比の中央値は 1.000 倍でした。Windows x64、Node.js 26.12.1、シード 1 で、16 ステップのウォームアップ後に 45 ステップの計測を 3 回行いました。

### 2D ライト · BVH の探索

[2D レイキャスター](examples/engine/raycast/hierarchy2.bokki)は光線の向きから境界ボックスの入口と出口を決めます。方向成分が負のゼロの場合も含め、光線がボックスの辺に沿って進む場合の交点を検出できるようになりました。`fd76c0b` と比べ、標準モジュールは 9,503 → 9,463 バイトに縮小しました。光線 524,288 本の処理時間は Wasm で 34.416 → 29.257 ms、JS で 68.304 → 59.095 ms でした（Node.js 26.12.1、シード 1、ウォームアップ 24 ステップ、計測 80 ステップ、各回の中央値 5 個の中央値）。

### 3D レイキャスティング · BVH の構築と更新

BVH の構築時に三角形のビン番号を記録し、ノードを分割するときに再利用します。一時保存にはレイ判定用の三角形バッファを使います。物体が動いても、固定された三角形だけを含む部分木の境界ボックスはそのまま使えます。

レイ判定の時間はほぼ変わりませんでした。標準ビルドは 36 バイト増え、`--shrink` では 39 バイト減りました。

| `--shrink` | 変更前 | 変更後 |
| --- | ---: | ---: |
| BVH の初期構築 · moving-256k | 32.264 ms | 31.358 ms |
| BVH の更新 · moving-256k | 2.185 ms | 1.400 ms |
| 光線追跡 · moving-4k | 2.510 ms | 2.510 ms |
| 光線追跡 · moving (16k) | 3.220 ms | 3.230 ms |
| 光線追跡 · moving-64k | 3.865 ms | 3.875 ms |
| 1 ステップ全体 · moving-256k | 8.068 ms | 7.220 ms |
| Wasm サイズ（バイト） | 10,691 | 10,652 |

Windows x64、Node.js 26.12.1、`--shrink`、32,400 ピクセルで `9dd5bac` と比較しました。初期構築は新しいインスタンス 11 個の中央値、フレーム時間は 5 回の測定結果です。比較した 20,217,600 ピクセルすべてで三角形 ID と色が一致しました。 [全 6 設定の結果と再現手順](docs/raycast-refit.md)

その後、BVH に格納済みの三角形の辺を再利用し、1 行分の作業バッファを半分にしました。`f0c5b0e` と別途比較した `--shrink` ビルドでは、光線追跡時間が `moving-256k` で 5.795 → 5.420 ms、`moving-4k` で 2.510 → 2.490 ms でした。モジュールは 10,635 → 10,351 バイトに縮小しました。4k の初回構築時間にはばらつきがありました（101 インスタンスの中央値 0.387 → 0.424 ms）。

### Wasm 最適化の測定結果 · `f47c3e7` → `a4c9528`

`--shrink` はインライン展開によるサイズの増加を見積もって抑えます。レベル 2 では `d[i] *= a` のような複合代入もベクトル化できます。`--safe` では範囲を先に確認し、条件を満たさない場合は元の順序で要素ごとに検査して実行します。

`f47c3e7` と`a4c9528`からそれぞれコンパイラとサンプルをビルドし、同じオプションで比較しました。`--shrink` はソースからビルドした場合に利用できます。`v0.1.0-rc.2` の配布版には含まれていません。

| ビルド | 変更前のバイト数 | 変更後のバイト数 | 時間比 |
| --- | ---: | ---: | ---: |
| 既定 | 172,142 | 171,728 | 1.000× |
| `--shrink` | 164,059 | 163,581 | 1.022× |
| `--optimize 2` | 172,954 | 172,528 | 1.013× |
| `--safe --optimize 2` | 315,570 | 311,842 | 1.005× |

サイズは 25 モジュールの合計です。時間比は 43 条件での **変更前の時間 ÷ 変更後の時間** の中央値です。1 を超えると変更後の方が高速です。既定ビルドでは 18 サンプルのバイナリが変更前と完全に一致しました。

2D 群集では揺らぎの計算の一部を 2 軸で共有し、3D レイキャスティングでは光源方向の各成分の逆数を同じ行のシャドウレイで再利用します。次の表は各サンプルの 1 ステップの実行時間です。

| サンプルと設定 | 変更前 ms | 変更後 ms | 時間比 |
| --- | ---: | ---: | ---: |
| 2D 群集 · flocking · 既定 | 0.54620 | 0.54770 | 0.997× |
| 2D 群集 · flocking · `--shrink` | 0.61930 | 0.57350 | 1.080× |
| 3D レイキャスティング · still-256k · 既定 | 9.27720 | 9.15070 | 1.014× |
| 3D レイキャスティング · still-256k · `--optimize 2` | 10.64050 | 10.53925 | 1.010× |
| 反応拡散 · 既定 | 0.24735 | 0.16515 | 1.498× |
| 3D テンプレート · 既定 | 0.02890 | 0.02605 | 1.109× |
| FFT · `--safe --optimize 2` | 0.04100 | 0.03220 | 1.273× |
| 画像フィルター · scalar · `--optimize 2` | 17.80000 | 14.68950 | 1.212× |
| 画像フィルター · simd · 既定 | 3.51005 | 2.88755 | 1.216× |

2D 群集の `crossing-2` は既定ビルドで 0.919 倍、3D レイキャスティングの `moving-256k` は `--shrink` で 0.924 倍でした。同一のバイナリでも時間差があり、環境や実行順序によって結果が変わります。

[全測定結果と再現手順](docs/loop-benchmarks.md)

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

流体の例では、各サブステップで近傍粒子の範囲を一度だけ記録します。粒子 16,000 個で別途 `3b24ea7` と比較したところ、Wasm の 1 ステップは 4.140 → 4.034 ms でした（各回の平均を 5 回分集計した中央値）。モジュールは 90 バイト小さくなり、この条件でグリッドの作業用メモリは約 213 KiB 増えました。

布のシミュレーションは 2 種類の横方向の制約で計算処理を共有し、四角形 4 個の伸びを同時に求めます。地面と接触しても固定した粒子は動きません。`0213767` と別途比較したところ、標準モジュールは 9,123 → 8,766 バイトに縮小しました。粒子 16,384 個で 5 回計測した 1 ステップの時間の中央値は 0.961 → 0.920 ms でした。

[ソフトウェアラスタライザー](examples/example-rasterizer/scene.bokki)は三角形ごとに描画範囲を一度だけ画面内に制限し、影の中では法線の補間と鏡面反射の計算を省きます。`d0885bd` と比較すると、512 × 512 での Wasm の処理時間は 1 フレームあたり 10.586 → 8.765 ms でした（画面表示を除く、5 回の平均値の中央値）。標準モジュールは 2,770 → 2,522 バイトに縮小し、gzip レベル 9 での圧縮後は 1,315 → 1,395 バイトに増えました。

2D と 3D の経路探索では、最初の検索時に通路の両端から取る余白の比率を計算し、A* と経路の平滑化で共有します。別途 `06a2dd4` と比較したところ、1 ステップに 512 件を検索する Wasm の実行時間は 2D で 10.09 → 9.08 ms、3D で 3.52 → 3.08 ms でした。各回の平均を求め、5 回の中央値を取りました。標準ビルドはそれぞれ 152 バイト増え、キャッシュは有向リンクごとに 8 バイト使います。

物理サンプルでは物体が占めるグリッドのセル番号を直接利用し、3D の速度を読み書きする SIMD コードを共通化しました。上と同じ条件で `6fc5aed` と別途比較した 5 回の中央値は、2D の剛体 10,000 個で 1.912 → 1.858 ms、3D の剛体 4,000 個で 2.151 → 2.096 ms でした。Wasm サイズはそれぞれ 15,271 → 14,709 バイト、21,004 → 19,667 バイトになりました。

<details>
<summary>測定を再現する</summary>

ルートでサンプルをビルドし、ベンチマークを実行するか、[127.0.0.1:8377](http://127.0.0.1:8377/?lang=ja) でサンプルを開いてください。macOS と Linux では先に `export CUPBOKKI="$PWD/cupbokki"` を実行します。

```sh
node examples/tools/build.js
node examples/tools/bench_wasm.js
node examples/tools/serve.js
```

</details>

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

[関数 2,000 個の WAT ベンチマーク](internal/wat/benchmark_test.go)では、アセンブルが **5.04 ms**、テキスト出力が **3.30 ms** でした。Go 1.27.5、GOMAXPROCS=32 で各 4 回測定した中央値です。

[サイズ回帰テスト](tests/size_corpus/)の 13 プログラムの出力は合計 **30,781 バイト**です。[WebAssembly 公式テストスイート](tests/specification/README.md)から選んだ 155 ファイルの **54,099 コマンド**がすべて合格しました。再現には Node.js と指定のテストスイートが必要です。

```sh
go test -count=1 ./...
```

[標準ライブラリ](docs/standard-library.md) · [JavaScript 連携](docs/javascript-host.md) · [C からの移植](docs/porting-from-c.md) · [診断コード](docs/diagnostics.md)

**0.1.0-rc.2 · 正式リリース前** · [MIT](LICENSE) © 2026 multteog · [第三者の著作権表示](THIRD_PARTY_NOTICES.md)
