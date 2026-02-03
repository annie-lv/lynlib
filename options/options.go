package aqoptions

// RunOption 运行时可选参数，使用泛型支持不同类型的配置结构。
type RunOption[T any] func(*T)

// ApplyRunOptions 应用运行时选项到配置结构。
func ApplyRunOptions[T any](opts []RunOption[T]) T {
	var cfg T
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return cfg
}
