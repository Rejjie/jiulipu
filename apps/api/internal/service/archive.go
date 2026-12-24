package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/Rejjie/jiulipu/apps/api/internal/models"
	"github.com/Rejjie/jiulipu/apps/api/internal/services"
)

// 故事详情与分享相关错误码，与 docs/API_CONTRACT.md 第 7 节一致。
const (
	CodeStoryNotFound  = "STORY_NOT_FOUND"
	CodeStoryForbidden = "STORY_FORBIDDEN"

	MessageStoryNotFound  = "这条故事找不到了"
	MessageStoryForbidden = "这条故事不属于当前设备"
)

const (
	// shareTextRunes 分享文案里引用的故事摘要长度。
	shareTextRunes = 80
	// shareURLPrefix 站内分享路径前缀，前端按 hash 路由打开。
	shareURLPrefix = "/#/s/"
)

// StoryDetail 单条故事详情，字段见 docs/API_CONTRACT.md 第 5 节。
type StoryDetail struct {
	StoryID     string             `json:"storyId"`
	Tier        int                `json:"tier"`
	Digits      []int              `json:"digits"`
	Level       int                `json:"level"`
	LevelName   string             `json:"levelName"`
	AbsurdValue int                `json:"absurdValue"`
	Story       string             `json:"story"`
	Chars       int                `json:"chars"`
	Coverage    float64            `json:"coverage"`
	CreatedAt   string             `json:"createdAt"`
	Segments    []services.Segment `json:"segments"`
}

// ShareData 公开分享数据，任何人持 shareId 可读。
type ShareData struct {
	ShareID     string             `json:"shareId"`
	StoryID     string             `json:"storyId"`
	Tier        int                `json:"tier"`
	DigitCount  int                `json:"digitCount"`
	Digits      []int              `json:"digits"`
	Level       int                `json:"level"`
	LevelName   string             `json:"levelName"`
	AbsurdValue int                `json:"absurdValue"`
	Story       string             `json:"story"`
	Chars       int                `json:"chars"`
	CreatedAt   string             `json:"createdAt"`
	Segments    []services.Segment `json:"segments"`
}

// ShareLink 分享文案与站内链接。shareId 直接复用 stories 的 public_id，不额外存储。
type ShareLink struct {
	ShareID     string `json:"shareId"`
	StoryID     string `json:"storyId"`
	Title       string `json:"title"`
	Text        string `json:"text"`
	URL         string `json:"url"`
	AbsurdValue int    `json:"absurdValue"`
}

// ArchiveService 读取已归档的故事并生成分享数据，不写库、不消耗配额。
type ArchiveService struct {
	db *gorm.DB
}

// NewArchiveService 构造故事档案服务。
func NewArchiveService(db *gorm.DB) *ArchiveService {
	return &ArchiveService{db: db}
}

// GetDetail 校验归属后返回单条故事详情。
func (s *ArchiveService) GetDetail(ctx context.Context, deviceKey, storyID string) (StoryDetail, error) {
	row, err := s.loadSuccess(ctx, storyID)
	if err != nil {
		return StoryDetail{}, err
	}
	if row.DeviceID != deviceKey {
		return StoryDetail{}, newStoryError(CodeStoryForbidden, MessageStoryForbidden, 403, nil)
	}
	return storyDetailFrom(row), nil
}

// CreateLink 校验归属后生成分享文案；shareId 复用 public_id，因此天然幂等。
func (s *ArchiveService) CreateLink(ctx context.Context, deviceKey, storyID string) (ShareLink, error) {
	detail, err := s.GetDetail(ctx, deviceKey, storyID)
	if err != nil {
		return ShareLink{}, err
	}

	return ShareLink{
		ShareID:     detail.StoryID,
		StoryID:     detail.StoryID,
		Title:       shareTitleOf(detail),
		Text:        shareTextOf(detail),
		URL:         shareURLPrefix + detail.StoryID,
		AbsurdValue: detail.AbsurdValue,
	}, nil
}

// GetShare 公开读取分享数据，不校验设备归属。
func (s *ArchiveService) GetShare(ctx context.Context, shareID string) (ShareData, error) {
	row, err := s.loadSuccess(ctx, shareID)
	if err != nil {
		return ShareData{}, err
	}
	if row.Story == nil || strings.TrimSpace(*row.Story) == "" {
		return ShareData{}, newStoryError(CodeStoryNotFound, MessageStoryNotFound, 404, nil)
	}

	story := strings.TrimSpace(*row.Story)
	return ShareData{
		ShareID:     row.PublicID,
		StoryID:     row.PublicID,
		Tier:        int(row.Tier),
		DigitCount:  int(row.DigitCount),
		Digits:      nonNilDigits(row.Digits),
		Level:       int(row.Level),
		LevelName:   services.LevelName(int(row.Level)),
		AbsurdValue: int(row.AbsurdValue),
		Story:       story,
		Chars:       int(row.Chars),
		CreatedAt:   row.CreatedAt.In(UsageLocation).Format(time.RFC3339),
		Segments:    services.BuildSegments(story, row.Digits),
	}, nil
}

// loadSuccess 只认成功记录：失败流水没有正文，对外一律按不存在处理。
func (s *ArchiveService) loadSuccess(ctx context.Context, storyID string) (models.Generation, error) {
	storyID = strings.TrimSpace(storyID)
	if storyID == "" {
		return models.Generation{}, newStoryError(CodeStoryNotFound, MessageStoryNotFound, 404, nil)
	}

	var row models.Generation
	err := s.db.WithContext(ctx).
		Where("public_id = ? AND status = ?", storyID, generationStatusSuccess).
		Take(&row).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return models.Generation{}, newStoryError(CodeStoryNotFound, MessageStoryNotFound, 404, nil)
	case err != nil:
		return models.Generation{}, newStoryError(CodeInternalError, MessageInternalError, 500, err)
	}
	return row, nil
}

func storyDetailFrom(row models.Generation) StoryDetail {
	story := ""
	if row.Story != nil {
		story = strings.TrimSpace(*row.Story)
	}
	return StoryDetail{
		StoryID:     row.PublicID,
		Tier:        int(row.Tier),
		Digits:      nonNilDigits(row.Digits),
		Level:       int(row.Level),
		LevelName:   services.LevelName(int(row.Level)),
		AbsurdValue: int(row.AbsurdValue),
		Story:       story,
		Chars:       int(row.Chars),
		Coverage:    row.Coverage,
		CreatedAt:   row.CreatedAt.In(UsageLocation).Format(time.RFC3339),
		Segments:    services.BuildSegments(story, row.Digits),
	}
}

func shareTextOf(detail StoryDetail) string {
	return fmt.Sprintf("摇出 %d 个数字，得到一段 L%d「%s」的故事：%s…",
		len(detail.Digits), detail.Level, detail.LevelName, excerptOf(detail.Story, shareTextRunes))
}

func shareTitleOf(detail StoryDetail) string {
	return fmt.Sprintf("就离谱 · L%d %s", detail.Level, detail.LevelName)
}

func nonNilDigits(digits []int) []int {
	if digits == nil {
		return []int{}
	}
	return digits
}
