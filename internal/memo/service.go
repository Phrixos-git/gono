package memo

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{
		repository: repository,
	}
}

// add　memoを追加するメソッド
// textに空文字が含まれる場合はエラーを返す
func (s *Service) Add(ctx context.Context, title string, text string) error {
	text = strings.TrimSpace(text)
	if title == "" {
		return errors.New("memo title is required")
	}

	text_cnt := utf8.RuneCountInString(text)

	if text_cnt >= 140 {
		return errors.New("memo text is too long. 140 characters max")
	}

	memo := Memo{
		Title:     title,
		Content:   text,
		CreatedAt: time.Now().Format(time.DateTime),
		UpdatedAt: time.Now().Format(time.DateTime),
	}

	return s.repository.Save(ctx, memo)
}

// 　作成したメモの一覧を返す
func (s *Service) List(ctx context.Context) ([]Memo, error) {
	return s.repository.List(ctx)
}

// 指定したIDのメモを表示する
func (s *Service) Show(ctx context.Context, id string) (Memo, error) {
	return s.repository.FindByID(ctx, id)
}

// 指定したIDのメモを削除する
func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repository.Delete(ctx, id)
}
