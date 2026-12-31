# levolution.info

Hugo で作り、GitHub Actions が毎日 6:17 (日本時間) に作り直して GitHub Pages に公開します。

- ブログ: はてなブログのフィードから新着 6 件
- 動画: YouTube の公式プレーヤーでアップロード動画の再生リストを表示 (ビルドでは取得しない)
- 取得に失敗した日は公開を中止し、前回のサイトを残す
- `watch` が週 1 回、更新の停止を Issue で知らせ、60 日ルールによる定期実行の停止を防ぐ

フォントは Tektur と Zen Kaku Gothic New (いずれも SIL OFL) を `static/fonts` から配信します。

文章は `layouts/home.html`、リンク集は `data/links.yaml`、件数と取得元は `hugo.toml` で変更します。

手元での確認:

```sh
(cd tools && go build -o ../bin/hugo github.com/gohugoio/hugo)
./bin/hugo server
```
