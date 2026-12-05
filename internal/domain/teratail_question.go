package domain

import "time"

type TeratailQuestion struct {
	title     string
	link      string
	createdAt time.Time
}

func (q TeratailQuestion) ToMarkdown() string {
	return "- " + convertTimeToString(q.createdAt) + " " + toMarkdownLink(q.title, q.link)
}

func (q TeratailQuestion) SortOrder() int64 {
	return q.createdAt.Unix()
}

func NewTeratailQuestion(title, link string, createdAt time.Time) TeratailQuestion {
	return TeratailQuestion{title: title, link: link, createdAt: createdAt}
}
