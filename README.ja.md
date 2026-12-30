<div align="center">

<img src="examples/paper-cup.svg" width="116" height="116" alt="CUPBOKKI">

[English](README.md) &nbsp; · &nbsp; [한국어](README.ko.md) &nbsp; · &nbsp; **日本語** &nbsp; · &nbsp; [简体中文](README.zh-CN.md)

# CUPBOKKI

Web アプリの計算部分だけを WebAssembly に切り出すために作ったコンパイラです。<br>実行ファイルひとつで **bokki script** または **WAT** を `.wasm` に変換します。

[ダウンロード](#ダウンロード) · [30 のサンプル](https://multteog.github.io/cupbokki/?lang=ja) · [実測値](#サンプルの実測値) · [言語仕様](docs/language.md) · [CLI と Go API](docs/command-line.md)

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

## 30 のサンプル

| 2D 流体 · 粒子 16,000 個 | 3D クロス · 粒子 16,384 個 |
| :---: | :---: |
| [![2D 流体 · 粒子 16,000 個](docs/screenshots/fluid-2d.png)](https://multteog.github.io/cupbokki/example-fluid-2d/index.html?lang=ja) | [![3D クロス · 粒子 16,384 個](docs/screenshots/cloth-3d.png)](https://multteog.github.io/cupbokki/example-cloth-3d/index.html?lang=ja) |

流体を計算する Wasm モジュールは **6,568 バイト**、布の動きを計算するモジュールは **8,766 バイト**です。各モジュールが線形メモリに書き込んだ状態を、WebGL2 レンダラーが型付き配列で読み取ります。サイズはシミュレーション用モジュールのみの値です。

**[サンプル一覧を開く](https://multteog.github.io/cupbokki/?lang=ja)** · 画像またはタイトルを選ぶと、WebGL2 対応ブラウザでそのまま実行できます。インストールは不要です。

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

[`056826d` との VXGI 移動比較](examples/tools/vxgi-motion.js)ではフレームごとに実行順を変え、6 回測定しました。各回の中央値の中央値は Wasm で 0.5932→0.3540 ms、JS で 0.7453→0.4515 ms でした。各エンジンで移動面を隣接ボクセルに分配し、読み出しも補間します。壁と床のコーン経路を保存し、箱の面ではサンプル間の間接光を補間します。箱を 0.01 ずつ 400 回動かすと、間接光のチャンネル別最大変化量は 0.2561→0.0075 に減りました。作業バッファは 758,592→967,856 バイト、モジュールは 2,750→5,004 バイトに増えました。

追加した描画サンプル 5 件には `8d05dda`、従来の例には `v0.1.0-rc.2` を使用しました。 規模ごとに 50 回の予備実行後、同じ処理を 200 回測定しました。**JS ÷ Wasm** はステップ時間の中央値の比で、各行に規模別の最小値と最大値を示します。2× の場合、Wasm の計算時間は JS の半分です。画面表示は含みません。 [測定データ](examples/results.json)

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
| <a href="https://multteog.github.io/cupbokki/example-culling/index.html?lang=ja"><img src="docs/screenshots/culling.png" width="144" alt="都市のカリング"></a> | [▶ 都市のカリング](https://multteog.github.io/cupbokki/example-culling/index.html?lang=ja) | 視野角を変えてミニマップで建物の可視性を確認 | 1.10–4.23× | [bokki](examples/example-culling/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-vxgi/index.html?lang=ja"><img src="docs/screenshots/vxgi.png" width="144" alt="VXGI · ボクセルコーン追跡"></a> | [▶ VXGI · ボクセルコーン追跡](https://multteog.github.io/cupbokki/example-vxgi/index.html?lang=ja) | 二重のボクセル空間で反射光を追跡 | 1.21–1.40× | [bokki](examples/example-vxgi/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-svogi/index.html?lang=ja"><img src="docs/screenshots/svogi.png" width="144" alt="SVOGI · 疎な八分木"></a> | [▶ SVOGI · 疎な八分木](https://multteog.github.io/cupbokki/example-svogi/index.html?lang=ja) | 空の領域を飛ばしてボクセル表面を探索 | 1.91–1.95× | [bokki](examples/example-svogi/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-sdfgi/index.html?lang=ja"><img src="docs/screenshots/sdfgi.png" width="144" alt="SDFGI · 距離場"></a> | [▶ SDFGI · 距離場](https://multteog.github.io/cupbokki/example-sdfgi/index.html?lang=ja) | 表面までの距離に応じて光線の歩幅を調整 | 1.84–2.42× | [bokki](examples/example-sdfgi/scene.bokki) |
| <a href="https://multteog.github.io/cupbokki/example-probe-gi/index.html?lang=ja"><img src="docs/screenshots/probe-gi.png" width="144" alt="ボクセル光プローブ"></a> | [▶ ボクセル光プローブ](https://multteog.github.io/cupbokki/example-probe-gi/index.html?lang=ja) | 格子点の方向別照明を補間 | 1.48–1.82× | [bokki](examples/example-probe-gi/scene.bokki) |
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

コンパイラは式の深さと Wasm 命令を記録する領域を事前に確保し、宣言された名前の未使用チェックを行います。`1cee047` と比較した [Go API ベンチマーク](tests/examples_benchmark_test.go)で全 25 例のコンパイルと検証にかかった時間は 46.794 → 44.614 ms、メモリ割り当て回数は 145,027 → 106,312 回でした。標準ビルドの出力は合計 168,730 バイトで、変更前とバイト単位で一致しました。Windows x64 でソースをメモリに読み込み、ワーカー 1 個で全例を 20 回ビルドした平均値を 21 回分集計した中央値です。

```sh
go test ./tests -run '^$' -bench BenchmarkCompileExamples -benchtime 20x -count 21
```

`--shrink` はソースからビルドした場合に利用できます。`v0.1.0-rc.2` の配布版には含まれません。この設定ではインライン展開を制限し、配列の添字から計算したバイト位置を再利用します。ループ外では同じビット列を繰り返す SIMD 定数をスカラー値と `splat` で表現できます。

### 2D ライト · BVH の探索

[2D レイキャスター](examples/engine/raycast/hierarchy2.bokki)は光線の向きから境界ボックスの入口と出口を決めます。方向成分が負のゼロの場合も含め、光線がボックスの辺に沿って進む場合の交点を検出できるようになりました。`fd76c0b` と比べ、標準モジュールは 9,503 → 9,463 バイトに縮小しました。光線 524,288 本の処理時間は Wasm で 34.416 → 29.257 ms、JS で 68.304 → 59.095 ms でした（Node.js 26.12.1、シード 1、ウォームアップ 24 ステップ、計測 80 ステップ、各回の中央値 5 個の中央値）。

### 3D レイキャスティング · BVH の構築と更新

BVH の構築時に三角形のビン番号を再利用し、物体が動いても静止した三角形だけの部分木は更新を省きます。陰影計算には光線判定用に保存した三角形の 2 辺を使います。

| 測定項目 · `0a51952` → `815b798` | 標準 | `--shrink` |
| --- | ---: | ---: |
| BVH の初期構築 · moving-256k | 35.877 → 31.143 ms | 36.265 → 32.359 ms |
| BVH の更新 · moving-256k | 2.250 → 1.385 ms | 2.250 → 1.415 ms |
| 光線追跡 · moving-4k | 2.660 → 2.480 ms | 2.650 → 2.510 ms |
| 光線追跡 · moving (16k) | 3.400 → 3.150 ms | 3.390 → 3.210 ms |
| 光線追跡 · moving-64k | 4.070 → 3.790 ms | 4.080 → 3.850 ms |
| ステップ全体 · moving-256k | 8.218 → 6.797 ms | 8.407 → 6.931 ms |
| Wasm サイズ（バイト） | 11,249 → 10,564 | 11,198 → 10,186 |

各バージョンのコンパイラで同じバージョンの例をビルドしました。Windows x64、Node.js 26.12.1、32,400 ピクセルで測定しました。256k の初期構築は新規インスタンス 11 個の中央値です。4k では 101 個のインスタンス間でばらつきがありました。フレーム時間は 5 回の中央値です。各ビルド設定で 20,217,600 ピクセルの三角形 ID と色が一致しました。 [6 設定の結果、ばらつきと再現手順](docs/raycast-refit.md)

### Wasm 最適化の測定結果 · `0a51952` → `2284061`

サイズは 25 モジュールの合計です。時間比は 43 ケースそれぞれの変更前の時間を変更後の時間で割った値の中央値です。コンパイラとサンプルの両方の変更を含みます。

| ビルド | 変更前のバイト数 | 変更後のバイト数 | 時間比 |
| --- | ---: | ---: | ---: |
| 既定 | 172,188 | 168,730 | 1.004× |
| `--shrink` | 164,041 | 156,753 | 1.007× |
| `--optimize 2` | 172,988 | 169,535 | 1.003× |
| `--safe --optimize 2` | 312,517 | 305,999 | 1.004× |

標準設定の時間比は 2D レイキャスティング（`tile-map`）が最小の 0.989 倍、SIMD 画像フィルタが最大の 1.456 倍でした。全 4 設定で最小だったのは `--safe --optimize 2` での 3D 群集移動（地形）の 0.970 倍です。小さな差は測定のばらつきでも生じます。 [全測定結果と再現手順](docs/loop-benchmarks.md)

`0d426ad` と別途比較した標準ビルドでは、2D 群集の近傍距離を保存する配列を全エージェントで再利用します。`crossing-2` で 80,000 体、各 8 近傍の場合、距離配列は 2,560,128 → 32 バイト、モジュールは 17,358 → 17,317 バイトになりました。1 ステップの実行時間は 22.036 → 21.946 ms と小幅な変化でした（ウォームアップ 24 ステップ、計測 80 ステップを 5 回）。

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

[関数 2,000 個の WAT ベンチマーク](internal/wat/benchmark_test.go)では、アセンブルが **4.91 ms**、テキスト出力が **3.29 ms** でした。Go 1.27.5、GOMAXPROCS=32 で各 100 回の平均時間を 9 回分集計した中央値です。

[サイズ回帰テスト](tests/size_corpus/)の 13 プログラムの出力は合計 **30,688 バイト**です。[WebAssembly 公式テストスイート](tests/specification/README.md)から選んだ 155 ファイルの **54,099 コマンド**がすべて合格しました。再現には Node.js と指定のテストスイートが必要です。

[サンプルの検証](tests/quality/examples.mjs)では 43 ケースをそれぞれ 2 種類の入力サイズで実行し、出力された状態、描画要素数、出力バッファを比較します。保存状態に含まれない地形メッシュや光線が当たった三角形の ID も確認します。

```sh
go test -count=1 ./...
```

[標準ライブラリ](docs/standard-library.md) · [JavaScript 連携](docs/javascript-host.md) · [C からの移植](docs/porting-from-c.md) · [診断コード](docs/diagnostics.md)

**0.1.0-rc.2 · 正式リリース前** · [MIT](LICENSE) © 2026 multteog · [第三者の著作権表示](THIRD_PARTY_NOTICES.md)
