package grpc

import (
	"fmt"

	ilmarinenv1 "github.com/martin0b101/ilmarinen/gen/ilmarinen/v1"
	"github.com/martin0b101/ilmarinen/internal/job"
)


var protoExecutionTypeMap = map[ilmarinenv1.ExecutionType]job.ExecutionType{
	ilmarinenv1.ExecutionType_EXECUTION_TYPE_NATIVE: job.ExecutionNative,
	ilmarinenv1.ExecutionType_EXECUTION_TYPE_PLUGIN: job.ExecutionPlugin,
	ilmarinenv1.ExecutionType_EXECUTION_TYPE_SANDBOX: job.ExecutionSandbox,

}

func ExecutionTypeFromProto(protoType ilmarinenv1.ExecutionType) (*job.ExecutionType, error) {
	executionType, ok := protoExecutionTypeMap[protoType]
	if !ok {
		return nil, fmt.Errorf("invalid type")
	}
	return &executionType, nil
}