package user

import (
	"context"
	"encoding/json"
	"sort"
	"strconv"
	"strings"

	"parrot-backend-go/internal/config"
	"parrot-backend-go/internal/dto"
	"parrot-backend-go/internal/model"
	"parrot-backend-go/kitex_gen/user"
	"parrot-backend-go/kitex_gen/user/userservice"
	"parrot-backend-go/kitex_gen/voice"
	"parrot-backend-go/kitex_gen/voice/voiceservice"
	"parrot-backend-go/pkg/response"
	"parrot-backend-go/pkg/util"

	"github.com/cloudwego/hertz/pkg/app"
	"gorm.io/gorm"
)

// Handler 用户接口处理器
type Handler struct {
	db          *gorm.DB
	client      userservice.Client
	voiceClient voiceservice.Client
	cfg         *config.Config
}

func NewHandler(db *gorm.DB, client userservice.Client, voiceClient voiceservice.Client, cfg *config.Config) *Handler {
	return &Handler{db: db, client: client, voiceClient: voiceClient, cfg: cfg}
}

// UpdateProfile PUT /api/users/profile（含头像上传）
func (h *Handler) UpdateProfile(ctx context.Context, c *app.RequestContext) {
	userID := c.MustGet("userID").(uint)

	req := &user.UpdateProfileReq{
		UserId: int64(userID),
	}

	if v := c.PostForm("username"); v != "" {
		req.Username = &v
	}
	phone := c.PostForm("phone")
	req.Phone = &phone
	age := c.PostForm("age")
	req.Age = &age
	if v := c.PostForm("gender"); v != "" {
		req.Gender = &v
	}

	uploadDir := "./uploads"
	if h.cfg != nil && h.cfg.UploadDir != "" {
		uploadDir = h.cfg.UploadDir
	}
	if file, err := c.FormFile("avatar"); err == nil {
		if avatarURL, err := util.SaveUpload(file, uploadDir); err == nil {
			req.AvatarUrl = &avatarURL
		}
	}

	u, err := h.client.UpdateProfile(ctx, req)
	if err != nil {
		response.Fail(c, 500, 500, "用户服务暂时不可用")
		return
	}

	response.OK(c, dto.SafeUser(u), "资料已更新")
}

// UpdatePassword PUT /api/users/password
func (h *Handler) UpdatePassword(ctx context.Context, c *app.RequestContext) {
	userID := c.MustGet("userID").(uint)
	var req struct {
		Q1              string `json:"q1"`
		Q2              string `json:"q2"`
		Q3              string `json:"q3"`
		Password        string `json:"password"`
		ConfirmPassword string `json:"confirmPassword"`
	}
	if err := c.BindAndValidate(&req); err != nil {
		response.Fail400(c, "请求参数错误")
		return
	}

	if req.Password == "" || req.ConfirmPassword == "" {
		response.Fail400(c, "请输入完整密码信息")
		return
	}
	if req.Password != req.ConfirmPassword {
		response.Fail400(c, "两次密码输入不一致")
		return
	}

	rpcReq := &user.UpdatePasswordReq{
		UserId:          int64(userID),
		Password:        req.Password,
		ConfirmPassword: req.ConfirmPassword,
		Q1:              &req.Q1,
		Q2:              &req.Q2,
		Q3:              &req.Q3,
	}

	_, err := h.client.UpdatePassword(ctx, rpcReq)
	if err != nil {
		msg := err.Error()
		if msg == "密保答案不匹配" || strings.Contains(msg, "密保") {
			response.Fail400(c, "密保答案不匹配")
			return
		}
		response.Fail(c, 500, 500, "用户服务暂时不可用")
		return
	}

	response.OK(c, nil, "密码修改成功")
}

// GetHistory GET /api/users/history
func (h *Handler) GetHistory(ctx context.Context, c *app.RequestContext) {
	userID := c.MustGet("userID").(uint)
	historyType := c.DefaultQuery("type", "all")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "12"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 12
	}

	var jobs []model.Job
	h.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&jobs)

	type historyItem struct {
		ID       string `json:"id"`
		ItemID   uint   `json:"itemId"`
		Type     string `json:"type"`
		Title    string `json:"title"`
		Date     string `json:"date"`
		Cover    string `json:"cover"`
		Status   string `json:"status"`
		AudioURL string `json:"audioUrl"`
	}

	var items []historyItem
	for _, j := range jobs {
		t := "audio"
		if j.Type == "teaching" {
			t = "video"
		}
		if historyType == "all" || historyType == t {
			items = append(items, historyItem{
				ID:     j.Type + "-" + strconv.Itoa(int(j.ID)),
				ItemID: j.ID, Type: t, Title: j.Title,
				Date:   j.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
				Status: j.Status, AudioURL: j.AudioURL,
			})
		}
	}

	if h.voiceClient != nil && (historyType == "all" || historyType == "voice") {
		voices, err := h.voiceClient.ListByUser(ctx, int64(userID))
		if err != nil {
			response.Fail(c, 500, 500, "声音服务暂时不可用")
			return
		}
		for _, v := range voices {
			if v == nil {
				continue
			}
			items = append(items, historyItem{
				ID:     "voice-" + strconv.Itoa(int(v.Id)),
				ItemID: uint(v.Id), Type: "voice", Title: v.Name,
				Date:  v.CreatedAt,
				Cover: v.CoverUrl, Status: v.Visibility, AudioURL: v.SampleAudioUrl,
			})
		}
	}

	sort.Slice(items, func(i, j int) bool { return items[i].Date > items[j].Date })

	total := len(items)
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	pageItems := items[start:end]
	if pageItems == nil {
		pageItems = []historyItem{}
	}

	response.Paginated(c, pageItems, int64(total), page, pageSize)
}

// GetInteractions GET /api/users/interactions
func (h *Handler) GetInteractions(ctx context.Context, c *app.RequestContext) {
	userID := c.MustGet("userID").(uint)
	tab := c.DefaultQuery("type", "all")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "12"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 12
	}

	resp, err := h.client.GetInteractions(ctx, &user.GetListReq{
		UserId:   int64(userID),
		Type:     tab,
		Page:     int32(page),
		PageSize: int32(pageSize),
	})
	if err != nil {
		response.Fail(c, 500, 500, "用户服务暂时不可用")
		return
	}

	var interactions []model.Interaction
	if err := json.Unmarshal(resp.Items, &interactions); err != nil {
		response.Fail(c, 500, 500, "互动数据解析失败")
		return
	}

	items := make([]map[string]interface{}, len(interactions))
	for i, item := range interactions {
		actorName := "匿名用户"
		actorAvatar := ""
		if item.ActorID > 0 {
			actor, err := h.client.GetUserByID(ctx, int64(item.ActorID))
			if err == nil && actor != nil {
				actorName = actor.Username
				actorAvatar = actor.AvatarUrl
			}
		}

		voiceName := "声音已删除"
		voiceCover := ""
		if h.voiceClient != nil {
			if v, err := h.voiceClient.ValidateForUser(ctx, &voice.ValidateVoiceReq{Id: int64(item.VoiceID), UserId: int64(userID)}); err == nil && v != nil {
				voiceName = v.Name
				voiceCover = v.CoverUrl
			} else if publics, err := h.voiceClient.ListPublic(ctx, &voice.ListPublicReq{Filter: "all"}); err == nil {
				for _, pv := range publics {
					if pv != nil && pv.Id == int64(item.VoiceID) {
						voiceName = pv.Name
						voiceCover = pv.CoverUrl
						break
					}
				}
			}
		}

		items[i] = map[string]interface{}{
			"id":          item.ID,
			"type":        item.Type,
			"actorName":   actorName,
			"actorAvatar": actorAvatar,
			"voiceName":   voiceName,
			"voiceCover":  voiceCover,
			"createdAt":   item.CreatedAt,
		}
	}

	response.Paginated(c, items, resp.Total, int(resp.Page), int(resp.PageSize))
}

// GetNotifications GET /api/users/notifications
func (h *Handler) GetNotifications(ctx context.Context, c *app.RequestContext) {
	userID := c.MustGet("userID").(uint)
	tab := c.DefaultQuery("type", "all")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "12"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 12
	}

	resp, err := h.client.GetNotifications(ctx, &user.GetListReq{
		UserId:   int64(userID),
		Type:     tab,
		Page:     int32(page),
		PageSize: int32(pageSize),
	})
	if err != nil {
		response.Fail(c, 500, 500, "用户服务暂时不可用")
		return
	}

	var notifications []model.Notification
	if err := json.Unmarshal(resp.Items, &notifications); err != nil {
		response.Fail(c, 500, 500, "通知数据解析失败")
		return
	}

	items := make([]map[string]interface{}, len(notifications))
	for i, n := range notifications {
		items[i] = dto.Notification(n)
	}

	response.Paginated(c, items, resp.Total, int(resp.Page), int(resp.PageSize))
}

// ReadNotification POST /api/users/notifications/:id/read
func (h *Handler) ReadNotification(ctx context.Context, c *app.RequestContext) {
	userID := c.MustGet("userID").(uint)
	notifID, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	_, err := h.client.ReadNotification(ctx, int64(userID), int64(notifID))
	if err != nil {
		response.Fail(c, 500, 500, "用户服务暂时不可用")
		return
	}

	response.OK(c, nil, "已标记为已读")
}
