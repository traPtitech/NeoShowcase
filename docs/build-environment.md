# ビルド時の環境変数

アプリに設定した環境変数は、コマンド方式ではビルドコマンドの実行時に環境変数として利用できます。Dockerfile 方式では BuildKit の secret として渡されるため、従来の `ARG` に代えて次のように指定してください。

```dockerfile
RUN --mount=type=secret,id=API_TOKEN,env=API_TOKEN,required=true your-build-command
```

Buildpack 方式では従来どおり platform の環境変数として渡されます。実行時の環境変数はデプロイ時に別途設定されます。

環境変数を使用する BuildKit ビルドでは、値の変更を反映するためキャッシュを使用しません。ビルドコマンドや Dockerfile、Buildpack が値を成果物やログに書き出した場合は、その内容が保存されます。既存のイメージに含まれた値はこの変更では削除されないため、必要に応じてイメージの削除と認証情報の更新を行ってください。
