# ダッシュボードの E2E テスト

本番ビルドのダッシュボードを実ブラウザ (Chromium) で操作します。相手は本物の gateway、controller、MariaDB で、偽物は外部システム (Git、builder、コンテナ基盤、ログやメトリクスの保存先など) だけです。

```sh
pnpm exec playwright install chromium   # 初回だけ
mise run test:e2e                       # リポジトリのルートで。DB を起動し、全部ビルドして実行
pnpm test:e2e                           # DB (localhost:5004) が起動済みなら
pnpm exec playwright test publish-app --ui   # ビルド済みの dist で1本だけ (src を変えたら先に pnpm build)
pnpm exec playwright show-report        # 失敗の調査 (トレース、スクリーンショット、サーバーのログ付き)
```

DB の場所は `NS_DB_HOST` と `NS_DB_PORT` で変えられます。WSL のミラーモードでは Docker の公開ポートに `127.0.0.1` で届かないことがあり、接続待ちで止まります。そのときは `NS_DB_HOST=ip6-localhost` を付けてください。

## クリティカルユーザージャーニー

| ジャーニー                                           | ファイル                               |
| ---------------------------------------------------- | -------------------------------------- |
| リポジトリの URL から、動いて公開されたアプリまで    | `journeys/deploy-runtime-app`          |
| 静的サイトをビルドして公開し、成果物を取り出す       | `journeys/deploy-static-site`          |
| プライベートリポジトリを登録する                     | `journeys/register-private-repository` |
| 失敗したビルドを調べて直す                           | `journeys/recover-failed-build`        |
| アプリを運用する (起動、停止、ログ、メトリクス)      | `journeys/operate-app`                 |
| URL とポートを公開する                               | `journeys/publish-app`                 |
| 環境変数を設定する                                   | `journeys/configure-env-vars`          |
| 共同で所有する、引き継ぐ、権限のない人には触らせない | `journeys/share-app`                   |
| 使わなくなったアプリを片付ける                       | `journeys/retire-app`                  |
| 多くのアプリの中から探す                             | `journeys/find-app`                    |
| SSH 鍵を登録する                                     | `journeys/manage-ssh-keys`             |
| MCP トークンを発行し、権限と失効を確認する           | `journeys/manage-mcp-tokens`           |
| バックエンドの障害をやり過ごす                       | `journeys/survive-outage`              |

ジャーニーによらず成り立つべきことは、次の2つが全ページで確かめます。ページを足したら `support/scenario.ts` の `givenEveryPage` に加えてください。

- `pages.spec.ts`: オーナー、他人、管理者のそれぞれで、どのページも URL から直接開け、何も枠からはみ出さない
- `mobile.spec.ts`: スマートフォンの画面幅でも、何も枠からはみ出さない (はみ出しの判定は `support/overflow.ts`)

## 自動で検査されること

- **ブラウザのエラー**: `console.error` と捕捉されない例外が1つでも出たテストは失敗します。わざと起こすときは `expectConsoleErrors(/.../)` で宣言します。
- **API の網羅**: 引数なしの実行では、ダッシュボードから一度も呼ばれない RPC があると失敗します (`support/rpcCoverage.ts`)。RPC を足したら、それを使うジャーニーも足してください。

## 書き方

```ts
test('...', async ({ page, given, outside }) => {
  const { app, repo } = await given.runningApp('shop') // 前提を作る
  const { eventually } = await skippableTime(page)
  await page.goto(`/apps/${app.id}`) // 画面を操作する

  await given.push(repo, 'fix: typo') // 外の世界で何かが起きる
  await button(page, 'Refresh Commit').click()
  const build = await outside.nextBuild(app.id) // builder に届くまで待つ
  await build.finish('succeeded')
  await eventually(() => soon(page.getByText('fix: typo')).toBeVisible()) // ポーリングを飛ばしながら待つ
})
```

| フィクスチャ | 役割                                                                                                        |
| ------------ | ----------------------------------------------------------------------------------------------------------- |
| `given`      | 前提を作る。`given.as('alice')` で API を直接呼び、結果の確認にも使う                                       |
| `outside`    | 外部システムを操作する。ビルドは `finish` を呼ぶまで終わらず、コンテナはデプロイされると動き出す            |
| `front`      | ブラウザとサーバーの間。障害は `fail`、遅延は `hold`、切断は `breakConnections` で起こす                    |
| `openAs`     | 同時に別の人でも開く。ログインユーザーは `alice` で、`test.use({ user: 'bob' })` で変わる。`admin` は管理者 |

- テストごとに専用のサーバーとデータベースが立つので、後片付けは要らず、並列に動きます。
- サーバーの処理は非同期です。操作の結果が画面に出るまでポーリング (10秒) が要るところは `eventually` を使います。`waitForTimeout` は使いません。
- サーバーが順序を決めていないもの (所有者など) は、順序に頼らず値で探します。

## 仕組み

`ns e2e` ([`cmd/e2e.go`](../../cmd/e2e.go)) が gateway と controller を1つのプロセスで動かし、専用のデータベースを作って、終わると消します。外部システムの偽物は [`pkg/test/fakes`](../../pkg/test/fakes) にあり、`support/outside.ts` から HTTP で操作します。

- 偽物は通常の `ns` には入りません (`-tags e2e` のときだけ)。
- wire は使っていません。サービスのコンストラクタの引数を変えたら `cmd/e2e.go` も直してください。
- ポートは20000番台を使います。同じ PC で2つ同時には実行できません。
