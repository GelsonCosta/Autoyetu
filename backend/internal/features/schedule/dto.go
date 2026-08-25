package schedule

type CreateScheduleRequest struct {
	CronExpr string `json:"cron_expr" binding:"required"`
}
