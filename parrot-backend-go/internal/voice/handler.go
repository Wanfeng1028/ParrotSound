package voice

import (
	"context"
	"strconv"
	"strings"

	"parrot-backend-go/internal/config"
	"parrot-backend-go/internal/dto"
	"parrot-backend-go/kitex_gen/user"
	"parrot-backend-go/kitex_gen/user/userservice"
	"parrot-backend-go/kitex_gen/voice"
	"parrot-backend-go/kitex_gen/voice/voiceservice"
	"parrot-backend-go/pkg/response"
	"parrot-backend-go/pkg/util"

	"github.com/cloudwego/hertz/pkg/app"
)

// Handler 网关侧声音 HTTP 处理器
type Handler struct {
	voiceClient voiceservice.Client
	userClient  userservice.Client
	cfg         *config.Config
}

func NewHandler(vc voiceservice.Client, uc userservice.Client, cfg *config.Config) *Handler {
	return &Handler{voiceClient: vc, userClient: uc, cfg: cfg}
}

// Library GET /api/voices/library（公开）
func (h *Handler) Library(ctx context.Context, c *app.RequestContext) {
	search := strings.ToLower(strings.TrimSpace(c.Query("search")))
	filter := c.DefaultQuery("filter", "all")

	voices, err := h.voiceClient.ListPublic(ctx, &voice.ListPublicReq{
		Search: search,
		Filter: filter,
	})
	if err != nil {
		response.Fail(c, 500, 500, "声音服务暂时不可用")
		return
	}

	userIDSet := map[int64]bool{}
	for _, v := range voices {
		userIDSet[v.UserId] = true
	}
	userIDs := make([]int64, 0, len(userIDSet))
	for id := range userIDSet {
		userIDs = append(userIDs, id)
	}

	userMap := map[int64]*user.User{}
	if len(userIDs) > 0 {
		users, _ := h.userClient.GetUsersByIDs(ctx, userIDs)
		for _, u := range users {
			userMap[u.Id] = u
		}
	}

	result := make([]map[string]interface{}, 0, len(voices))
	for _, v := range voices {
		item := dto.VoiceModel(v)
		authorName := "未知用户"
		authorAvatar := ""
		if u, ok := userMap[v.UserId]; ok && u != nil {
			authorName = u.Username
			authorAvatar = u.AvatarUrl
		}
		item["authorName"] = authorName
		item["authorAvatar"] = authorAvatar
		result = append(result, item)
	}
	response.OK(c, result)
}

// My GET /api/voices/my
func (h *Handler) My(ctx context.Context, c *app.RequestContext) {
	userID := c.MustGet("userID").(uint)
	voices, err := h.voiceClient.ListByUser(ctx, int64(userID))
	if err != nil {
		response.Fail(c, 500, 500, "声音服务暂时不可用")
		return
	}
	response.OK(c, dto.VoiceModels(voices))
}

// Create POST /api/voices（multipart/form-data）
func (h *Handler) Create(ctx context.Context, c *app.RequestContext) {
	userID := c.MustGet("userID").(uint)
	name := strings.TrimSpace(c.PostForm("name"))
	if name == "" {
		response.Fail400(c, "请输入模型名称")
		return
	}

	uploadDir := "./uploads"
	if h.cfg != nil && h.cfg.UploadDir != "" {
		uploadDir = h.cfg.UploadDir
	}

	var coverURL, sampleAudioURL string
	if cover, err := c.FormFile("cover"); err == nil {
		if url, err := util.SaveUpload(cover, uploadDir); err == nil {
			coverURL = url
		}
	}
	if sample, err := c.FormFile("sample"); err == nil {
		if url, err := util.SaveUpload(sample, uploadDir); err == nil {
			sampleAudioURL = url
		}
	}

	v, err := h.voiceClient.Create(ctx, &voice.CreateVoiceReq{
		UserId:         int64(userID),
		Name:           name,
		Description:    c.PostForm("description"),
		Tag:            c.DefaultPostForm("tag", "未分类"),
		Visibility:     c.DefaultPostForm("visibility", "private"),
		Language:       c.DefaultPostForm("language", "cn"),
		CoverUrl:       coverURL,
		SampleAudioUrl: sampleAudioURL,
	})
	if err != nil {
		response.Fail400(c, err.Error())
		return
	}

	response.OK(c, dto.VoiceModel(v), "声音模型已创建")
}

// UpdateVisibility PATCH /api/voices/:id/visibility
func (h *Handler) UpdateVisibility(ctx context.Context, c *app.RequestContext) {
	userID := c.MustGet("userID").(uint)
	voiceID, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req struct {
		Visibility string `json:"visibility"`
	}
	if err := c.BindAndValidate(&req); err != nil {
		response.Fail400(c, "请求参数错误")
		return
	}

	ok, err := h.voiceClient.UpdateVisibility(ctx, &voice.UpdateVisibilityReq{
		Id:         int64(voiceID),
		UserId:     int64(userID),
		Visibility: req.Visibility,
	})
	if err != nil || !ok {
		response.Fail404(c, "声音模型不存在")
		return
	}

	voices, _ := h.voiceClient.ListByUser(ctx, int64(userID))
	for _, v := range voices {
		if v != nil && uint64(v.Id) == voiceID {
			response.OK(c, dto.VoiceModel(v), "可见性已更新")
			return
		}
	}
	response.OK(c, nil, "可见性已更新")
}

// Delete DELETE /api/voices/:id
func (h *Handler) Delete(ctx context.Context, c *app.RequestContext) {
	userID := c.MustGet("userID").(uint)
	voiceID, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	ok, err := h.voiceClient.Delete(ctx, &voice.DeleteVoiceReq{
		Id:     int64(voiceID),
		UserId: int64(userID),
	})
	if err != nil || !ok {
		response.Fail404(c, "声音模型不存在")
		return
	}
	response.OK(c, nil, "声音模型已删除")
}

// DescribeAI POST /api/voices/describe-ai
func (h *Handler) DescribeAI(ctx context.Context, c *app.RequestContext) {
	var req struct {
		Name   string `json:"name"`
		Prompt string `json:"prompt"`
		Model  string `json:"model"`
	}
	if err := c.BindAndValidate(&req); err != nil {
		response.Fail400(c, "请求参数错误")
		return
	}

	content, err := h.voiceClient.DescribeAI(ctx, &voice.DescribeReq{
		Name:   req.Name,
		Prompt: req.Prompt,
		Model:  req.Model,
	})
	if err != nil {
		response.Fail400(c, "AI 描述生成失败")
		return
	}
	response.OK(c, map[string]interface{}{"raw": content}, "AI 描述生成成功")
}
