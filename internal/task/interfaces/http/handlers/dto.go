package handlers

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token string `json:"token"`
}

type messageResponse struct {
	Message string `json:"message"`
}

type createTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	TeamID      int64  `json:"team_id"`
	AssigneeID  int64  `json:"assignee_id"`
}

type updateTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
	AssigneeID  int64  `json:"assignee_id"`
}

type addCommentRequest struct {
	Content string `json:"content"`
}

type createTeamRequest struct {
	Name string `json:"name"`
}

type inviteRequest struct {
	UserID int64  `json:"user_id"`
	Role   string `json:"role"`
}
