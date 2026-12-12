package executor

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/shangnings/lake/internal/domain/entity"
	"github.com/shangnings/lake/internal/domain/port"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
)

// PythonScriptExecutor Python 脚本执行器
// 调用 tools/trading/stocks_detector_db.py 执行选股任务
type PythonScriptExecutor struct {
	taskRepo persistence.TaskRepository
}

// NewPythonScriptExecutor 创建 Python 脚本执行器
func NewPythonScriptExecutor(taskRepo persistence.TaskRepository) *PythonScriptExecutor {
	return &PythonScriptExecutor{
		taskRepo: taskRepo,
	}
}

// Execute 执行 Python 选股脚本
func (e *PythonScriptExecutor) Execute(ctx context.Context, task *entity.Task) *port.ExecuteResult {
	startTime := time.Now()
	log.Info().Uint("taskID", task.ID).Msg("[PythonExecutor] 开始执行 Python 选股脚本")

	// 1. 查找 Python 脚本
	scriptPath := findScript("stocks_detector_db.py")
	if scriptPath == "" {
		errMsg := "检测脚本 stocks_detector_db.py 未找到"
		log.Error().Msg("[PythonExecutor] " + errMsg)
		return &port.ExecuteResult{
			Status:       "failed",
			DurationSec:  int(time.Since(startTime).Seconds()),
			ResultCount:  0,
			ErrorMessage: errMsg,
		}
	}

	scriptDir := filepath.Dir(scriptPath)

	// 2. 检查 Python 环境
	pythonCmd := findPython()
	if pythonCmd == "" {
		errMsg := "Python 环境未找到，请安装 Python 3"
		log.Error().Msg("[PythonExecutor] " + errMsg)
		return &port.ExecuteResult{
			Status:       "failed",
			DurationSec:  int(time.Since(startTime).Seconds()),
			ResultCount:  0,
			ErrorMessage: errMsg,
		}
	}

	// 3. 执行 Python 脚本
	cmd := exec.CommandContext(ctx, pythonCmd, scriptPath, fmt.Sprintf("--task_id=%d", task.ID))
	cmd.Dir = scriptDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		errMsg := fmt.Sprintf("Python 脚本执行失败: %v, stderr: %s", err, stderr.String())
		log.Error().Err(err).Str("stderr", stderr.String()).Msg("[PythonExecutor] " + errMsg)
		return &port.ExecuteResult{
			Status:       "failed",
			DurationSec:  int(time.Since(startTime).Seconds()),
			ResultCount:  0,
			ErrorMessage: errMsg,
		}
	}

	duration := int(time.Since(startTime).Seconds())
	log.Info().
		Uint("taskID", task.ID).
		Int("duration", duration).
		Str("stdout", stdout.String()).
		Msg("[PythonExecutor] Python 选股脚本执行完成")

	return &port.ExecuteResult{
		Status:       "success",
		DurationSec:  duration,
		ResultCount:  0,
		ErrorMessage: "",
	}
}

// findPython 查找可用的 Python 命令
func findPython() string {
	// 优先使用 python3
	if _, err := exec.LookPath("python3"); err == nil {
		return "python3"
	}
	if _, err := exec.LookPath("python"); err == nil {
		return "python"
	}
	return ""
}

// findScript 查找指定名称的 Python 脚本文件
func findScript(name string) string {
	searchPaths := []string{
		"./tools/trading/" + name,
		"../tools/trading/" + name,
		filepath.Join("tools", "trading", name),
	}

	// 从 go.mod 所在目录查找
	if cwd, err := os.Getwd(); err == nil {
		searchPaths = append(searchPaths,
			filepath.Join(cwd, "tools", "trading", name),
			filepath.Join(cwd, "..", "tools", "trading", name),
		)
	}

	for _, path := range searchPaths {
		if _, err := os.Stat(path); err == nil {
			absPath, _ := filepath.Abs(path)
			return absPath
		}
	}
	return ""
}
