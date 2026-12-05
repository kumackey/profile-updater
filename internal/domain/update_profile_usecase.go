package domain

import (
	"context"
	"fmt"
	"net/url"
	"sort"
	"time"
)

// DefaultMaxLines はデフォルトでの最大行数
const DefaultMaxLines = 5

type UpdateProfileUsecase struct {
	profileIO      ProfileIO
	connpassClient ConnpassClient
	qiitaClient    QiitaClient
	rssClient      RssClient
	teratailClient TeratailClient
}

type UpdateProfileUsecaseInput struct {
	zennUserID        string
	zennMaxArticles   int
	connpassNickname  string
	connpassMaxEvents int
	qiitaUserID       string
	qiitaMaxArticles  int
	QiitaSortByLgtm   bool

	hatenaBlogDomain     string
	hatenaMaxArticles    int
	teratailUserID       string
	teratailMaxQuestions int
}

func (u *UpdateProfileUsecase) Exec(ctx context.Context, input *UpdateProfileUsecaseInput) error {
	profile, err := u.profileIO.Scan()
	if err != nil {
		return err
	}

	// 入力が指定されたサービスだけを順に置き換える
	updaters := []struct {
		enabled bool
		update  func(context.Context, *UpdateProfileUsecaseInput, *Profile) (*Profile, error)
	}{
		{input.zennUserID != "", u.updateZenn},
		{input.connpassNickname != "", u.updateConnpass},
		{input.qiitaUserID != "", u.updateQiita},
		{input.hatenaBlogDomain != "", u.updateHatena},
		{input.teratailUserID != "", u.updateTeratail},
	}

	for _, updater := range updaters {
		if !updater.enabled {
			continue
		}

		profile, err = updater.update(ctx, input, profile)
		if err != nil {
			return err
		}
	}

	return u.profileIO.Write(profile)
}

func (u *UpdateProfileUsecase) updateZenn(
	ctx context.Context, input *UpdateProfileUsecaseInput, profile *Profile,
) (*Profile, error) {
	// https://zenn.dev/zenn/articles/zenn-feed-rss
	zu, err := url.Parse("https://zenn.dev/")
	if err != nil {
		return nil, fmt.Errorf("failed to parse zenn url: %w", err)
	}

	items, err := u.fetchRssItems(ctx, zu.JoinPath(input.zennUserID, "feed"))
	if err != nil {
		return nil, fmt.Errorf("failed to fetch zenn items: %w", err)
	}

	replaced, err := profile.ReplaceZenn(ToMarkdown(items, input.zennMaxArticles))
	if err != nil {
		return nil, fmt.Errorf("failed to replace zenn: %w", err)
	}

	return replaced, nil
}

func (u *UpdateProfileUsecase) updateHatena(
	ctx context.Context, input *UpdateProfileUsecaseInput, profile *Profile,
) (*Profile, error) {
	// https://help.hatenablog.com/entry/rss
	hu := &url.URL{Scheme: "https", Host: input.hatenaBlogDomain, Path: "/rss"}

	items, err := u.fetchRssItems(ctx, hu)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch hatena items: %w", err)
	}

	replaced, err := profile.ReplaceHatena(ToMarkdown(items, input.hatenaMaxArticles))
	if err != nil {
		return nil, fmt.Errorf("failed to replace hatena: %w", err)
	}

	return replaced, nil
}

// fetchRssItems はRSSの記事を新しい順で返す。
func (u *UpdateProfileUsecase) fetchRssItems(ctx context.Context, feedURL *url.URL) ([]RssItem, error) {
	items, err := u.rssClient.FetchItems(ctx, feedURL)
	if err != nil {
		return nil, err
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].SortOrder() > items[j].SortOrder()
	})

	return items, nil
}

func (u *UpdateProfileUsecase) updateConnpass(
	ctx context.Context, input *UpdateProfileUsecaseInput, profile *Profile,
) (*Profile, error) {
	const readmeURL = "https://github.com/kumackey/profile-updater?tab=readme-ov-file#connpass"

	if time.Now().After(time.Date(2024, 5, 23, 0, 0, 0, 0, time.UTC)) {
		fmt.Printf("WARNING: connpassのサポートは2024年5月23日を以て廃止されました。\n"+
			"connpassの処理はスキップされます。\n"+
			"詳細はREADMEをご確認ください: %s\n", readmeURL,
		)
		return profile, fmt.Errorf("connpassのサポートは廃止しました。詳細はREADMEをご確認ください: %s", readmeURL)
	}

	fmt.Printf("WARNING: connpassのサポートは2024年5月23日以降に廃止されます。詳細はREADMEをご確認ください: %s\n", readmeURL)

	connpassList, err := u.connpassClient.FetchEventList(ctx, input.connpassNickname)
	if err != nil {
		return nil, err
	}

	sort.Slice(connpassList, func(i, j int) bool {
		return connpassList[i].SortOrder() > connpassList[j].SortOrder()
	})

	return profile.ReplaceConnpass(ToMarkdown(connpassList, input.connpassMaxEvents))
}

func (u *UpdateProfileUsecase) updateQiita(
	ctx context.Context, input *UpdateProfileUsecaseInput, profile *Profile,
) (*Profile, error) {
	qiitaArticleList, err := u.qiitaClient.FetchArticleList(ctx, input.qiitaUserID, input.qiitaMaxArticles)
	if err != nil {
		return nil, err
	}

	if input.QiitaSortByLgtm {
		sort.Slice(qiitaArticleList, func(i, j int) bool {
			return qiitaArticleList[i].LGTMs() > qiitaArticleList[j].LGTMs()
		})
	} else {
		sort.Slice(qiitaArticleList, func(i, j int) bool {
			return qiitaArticleList[i].SortOrder() > qiitaArticleList[j].SortOrder()
		})
	}

	return profile.ReplaceQiita(ToMarkdown(qiitaArticleList, input.qiitaMaxArticles))
}

func (u *UpdateProfileUsecase) updateTeratail(
	ctx context.Context, input *UpdateProfileUsecaseInput, profile *Profile,
) (*Profile, error) {
	questions, err := u.teratailClient.FetchQuestionList(ctx, input.teratailUserID, input.teratailMaxQuestions)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch teratail questions: %w", err)
	}

	sort.Slice(questions, func(i, j int) bool {
		return questions[i].SortOrder() > questions[j].SortOrder()
	})

	replaced, err := profile.ReplaceTeratail(ToMarkdown(questions, input.teratailMaxQuestions))
	if err != nil {
		return nil, fmt.Errorf("failed to replace teratail: %w", err)
	}

	return replaced, nil
}

func NewUpdateProfileUsecase(
	profileIO ProfileIO, connpassClient ConnpassClient, qiitaClient QiitaClient, rssClient RssClient,
	teratailClient TeratailClient,
) UpdateProfileUsecase {
	return UpdateProfileUsecase{
		profileIO:      profileIO,
		connpassClient: connpassClient,
		qiitaClient:    qiitaClient,
		rssClient:      rssClient,
		teratailClient: teratailClient,
	}
}

func NewUpdateProfileUseCaseInput(
	zennUserID string,
	zennMaxArticles int,
	connpassNickname string,
	connpassMaxEvents int,
	qiitaUserID string,
	qiitaMaxArticles int,
	qiitaSortByLgtm bool,
	hatenaBlogDomain string,
	hatenaMaxArticles int,
	teratailUserID string,
	teratailMaxQuestions int,
) *UpdateProfileUsecaseInput {
	return &UpdateProfileUsecaseInput{
		zennUserID:        zennUserID,
		zennMaxArticles:   zennMaxArticles,
		connpassNickname:  connpassNickname,
		connpassMaxEvents: connpassMaxEvents,
		qiitaUserID:       qiitaUserID,
		qiitaMaxArticles:  qiitaMaxArticles,
		QiitaSortByLgtm:   qiitaSortByLgtm,

		hatenaBlogDomain:     hatenaBlogDomain,
		hatenaMaxArticles:    hatenaMaxArticles,
		teratailUserID:       teratailUserID,
		teratailMaxQuestions: teratailMaxQuestions,
	}
}
