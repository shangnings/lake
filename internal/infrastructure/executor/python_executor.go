package executor

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/shangnings/lake/internal/domain/entity"
	"github.com/shangnings/lake/internal/domain/port"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
)

// PythonScriptExecutor Python 策略执行器
// 通过 chan-service HTTP API 执行 Python 选股任务。
type PythonScriptExecutor struct {
	taskRepo persistence.TaskRepository
}

// NewPythonScriptExecutor 创建 Python 策略执行器
func NewPythonScriptExecutor(taskRepo persistence.TaskRepository) *PythonScriptExecutor {
	return &PythonScriptExecutor{
		taskRepo: taskRepo,
	}
}

// Execute 通过 chan-service 执行 Python 选股任务
func (e *PythonScriptExecutor) Execute(ctx context.Context, task *entity.Task) *port.ExecuteResult {
	startTime := time.Now()
	log.Info().Uint("taskID", task.ID).Msg("[PythonExecutor] 开始调用 chan-service 执行 Python 选股任务")

	baseURL := strings.TrimRight(os.Getenv("LAKE_CHAN_SERVICE_URL"), "/")
	if baseURL == "" {
		baseURL = "http://localhost:9081"
	}
	endpoint := fmt.Sprintf("%s/api/screening/tasks/%d/run", baseURL, task.ID)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, nil)
	if err != nil {
		return e.failed(startTime, fmt.Sprintf("创建 chan-service 请求失败: %v", err))
	}

	client := &http.Client{Timeout: 10 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return e.failed(startTime, fmt.Sprintf("调用 chan-service 失败: %v", err))
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return e.failed(startTime, fmt.Sprintf("读取 chan-service 响应失败: %v", err))
	}
	if resp.StatusCode != http.StatusOK {
		var errorResponse struct {
			Detail string `json:"detail"`
		}
		if json.Unmarshal(body, &errorResponse) == nil && errorResponse.Detail != "" {
			return e.failed(startTime, fmt.Sprintf("chan-service: %s", errorResponse.Detail))
		}
		return e.failed(startTime, fmt.Sprintf("chan-service 返回状态 %d: %s", resp.StatusCode, string(body)))
	}

	var result struct {
		Status       string `json:"status"`
		ResultCount  int    `json:"result_count"`
		ErrorMessage string `json:"error"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return e.failed(startTime, fmt.Sprintf("解析 chan-service 响应失败: %v", err))
	}
	if result.Status != "" && result.Status != "success" {
		message := result.ErrorMessage
		if message == "" {
			message = result.Status
		}
		return e.failed(startTime, message)
	}

	duration := int(time.Since(startTime).Seconds())
	log.Info().
		Uint("taskID", task.ID).
		Int("duration", duration).
		Int("results", result.ResultCount).
		Msg("[PythonExecutor] chan-service Python 选股任务完成")

	return &port.ExecuteResult{
		Status:       "success",
		DurationSec:  duration,
		ResultCount:  result.ResultCount,
		ErrorMessage: "",
	}
}

func (e *PythonScriptExecutor) failed(startTime time.Time, message string) *port.ExecuteResult {
	log.Error().Str("error", message).Msg("[PythonExecutor] Python 策略执行失败")
	return &port.ExecuteResult{
		Status:       "failed",
		DurationSec:  int(time.Since(startTime).Seconds()),
		ResultCount:  0,
		ErrorMessage: message,
	}
}
