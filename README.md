# 2D Explosion Simulator (Go / JavaScript / Swift)

パーティクルシステムと物理演算を用いた、マルチ言語対応の2D爆発シミュレーターです。
クリック（またはタップ）した地点から、**衝撃波・火花・煙・破片（デブリ）**の4層構造による爆発エフェクトと**カメラシェイク**が発生します。

## ✨ 主な機能・演出

* **衝撃波リング (Shockwave):** 爆発の中心から高速で膨張し、減衰しながら消えるリングエフェクト。
* **火花パーティクル (Sparks):** 極座標からの放射状初速、空気抵抗、重力、加算合成（Additive Blending）による発光表現。
* **煙パーティクル (Smoke):** 熱による上昇気流（負の重力）を受けながらゆっくり拡散し、長く滞留する煙の表現。
* **破片の物理バウンド (Debris):** 回転しながら飛散し、画面下端（地面）や左右の壁で反発・摩擦減速して跳ねる物理挙動。
* **カメラシェイク (Camera Shake):** 爆発の瞬間に画面全体が揺れ、指数関数的に収束するインパクト演出。

---

## 📁 ディレクトリ構成例

```text
2d-explosion-simulator/
├── js/
│   └── index.html          # HTML5 Canvas 実装（ブラウザ単体で動作）
├── go/
│   ├── go.mod
│   └── main.go             # Go + Ebitengine 実装
└── swift/
    └── GameScene.swift     # Swift + SpriteKit 実装（iOS / macOS 対応）
```
🚀 セットアップと実行方法
​1. JavaScript (HTML5 Canvas)
​外部ライブラリやビルド環境は不要です。
​1. js/index.html を任意のWebブラウザ（Chrome, Safari, Firefox, Edgeなど）で開きます。
​2. 画面内の任意の場所をクリックすると爆発が発生します。
​2. Go (Ebitengine)
​Go 1.21 以上がインストールされている環境で実行できます。
cd go
go mod init explosion-sim
go get [github.com/hajimehoshi/ebiten/v2](https://github.com/hajimehoshi/ebiten/v2)
go run main.go
​操作: ウィンドウ内を左クリックで爆発が発生します。
​※ Linux環境で実行する場合は、Ebitengineの要件に従い X11 / Wayland 関連の開発パッケージが必要になる場合があります。
​3. Swift (SpriteKit)
​Xcode（macOS）を使用して iOS / iPadOS / macOS アプリとして実行できます。
​1. Xcode を開き、Create New Project > Game（iOS または macOS）を選択します。
​2. Game Technology に SpriteKit、Language に Swift を指定してプロジェクトを作成します。
​3. 自動生成された GameScene.swift の中身を、本リポジトリの swift/GameScene.swift のコードに置き換えます。
​4. Cmd + R でビルド・実行し、画面をタップ（またはクリック）します。
​🛠 物理パラメータのカスタマイズ
​各言語のコード内の以下の数値を調整することで、爆発の規模や質感を変更できます。
パラメータ 説明 調整の目安
パーティクル数 火花・煙・破片の生成数 増やすと豪快になり、減らすと軽量化します
空気抵抗 (Damping) 0.95 〜 0.96 付近の減衰係数 1.0 に近づけるほど遠くまで飛び散ります
反発係数 (Restitution) 破片（デブリ）が地面で跳ねる強さ 0.0（跳ねない）〜 1.0（完全弾性衝突）
シェイク強度 (Shake) 爆発直後のカメラの揺れ幅 数値を大きくするとより重厚な爆発になります

📄 License
​MIT License
