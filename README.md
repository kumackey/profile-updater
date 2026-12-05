# Profile Updater

ZennやQiita、はてなブログの記事、teratailの質問のリストを取得し、Githubのプロフィールを更新します。

# 結果例

![](./res/readme_output.png)
![](./res/readme_result.png)

# Get Started

以下参照。分かりにくいところあったら是非フィードバックください🙏

https://github.com/kumackey/profile-updater/blob/main/docs/README.md

# How to use

## withのパラメータ

| パラメータ名                | 必須か | 説明                                   |
|-----------------------|-----|--------------------------------------|
| `qiita_user_id`       | NO  | QiitaのユーザID                          |
| `qiita_max_articles`  | NO  | Qiitaの表示したい最大記事数。デフォルトは5             |
| `zenn_user_id`        | NO  | ZennのユーザID                           |
| `zenn_max_articles`   | NO  | Zennの表示したい最大記事数。デフォルトは5              |
| `hatena_blog_domain`  | NO  | はてなブログのドメイン(例: `example.hatenablog.com`) |
| `hatena_max_articles` | NO  | はてなブログの表示したい最大記事数。デフォルトは5          |
| `teratail_user_id`    | NO  | teratailのユーザID                       |
| `teratail_max_questions` | NO  | teratailの表示したい最大質問数。デフォルトは5         |

## qiita

withのパラメータとして`qiita_user_id`を指定してください。 その上で、README.md内に以下記述を追加してください。

```text:README.md
<!-- profile updater begin: qiita -->
<!-- profile updater end: qiita -->
```

## zenn

withのパラメータとして`zenn_user_id`を指定してください。 その上で、README.md内に以下記述を追加してください。

```text:README.md
<!-- profile updater begin: zenn -->
<!-- profile updater end: zenn -->
```

## はてなブログ

withのパラメータとして`hatena_blog_domain`を指定してください。独自ドメインも指定できます。 その上で、README.md内に以下記述を追加してください。

```text:README.md
<!-- profile updater begin: hatena -->
<!-- profile updater end: hatena -->
```

記事はブログのRSSから取得するため、表示できるのはRSSに含まれる件数までです。

## teratail

自分が投稿した質問を表示します。withのパラメータとして`teratail_user_id`を指定してください。 その上で、README.md内に以下記述を追加してください。

```text:README.md
<!-- profile updater begin: teratail -->
<!-- profile updater end: teratail -->
```

## connpass

<B>イベントサーチAPIの無料提供が廃止されるため、2024年5月23日(木)以降にconnpassのサポートを終了しました。</B>

## 定期更新の仕方(おすすめ)

Github Actionsではcron式でのアクション実行に対応しているので、以下のように書くことで1日1回のプロフィール更新をさせることができます。

```
on:
  schedule:
    - cron: '0 0 * * *'
  workflow_dispatch:
```

## replace statement not found って言われるんやけど

README.md内に`<!-- profile updater begin: ...`の記述がないと起こります。 各説明を参考に、`README.md`に追記してください。

## この機能くれ！

issueかプルリクエストかSNSでのメッセージをお待ちしてます。

## おい、バグってんぞ！

issueかプルリクエストかSNSでのメッセージをお待ちしてます。
