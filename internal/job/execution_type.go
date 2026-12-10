package job


type ExecutionType string

const (
    ExecutionNative  ExecutionType = "native"
    ExecutionPlugin  ExecutionType = "plugin"
    ExecutionSandbox ExecutionType = "sandbox"
)