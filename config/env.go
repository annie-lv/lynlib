package config

import "os"

var projectName string

// GetProjectName 获取当前项目名字
// 从环境变量中获取项目名称 环境变量为PROJECT_NAME
func GetProjectName() string {
	if projectName != "" {
		return projectName
	}
	projectName = Getenv("PROJECT_NAME")
	return projectName
}

// Getenv 获取环境变量
func Getenv(key string) string {
	return os.Getenv(key)
}
