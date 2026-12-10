package operations


type Registry struct {
	operations map[string]Operation
}

func NewRegistry() *Registry{
	return &Registry{
		operations: make(map[string]Operation),
	}
}

func (r *Registry) Register(op Operation) error {
	operationType := op.Type()

	_, exist := r.operations[operationType]
	if exist {
		return ErrOperationAlreadyRegistered
	}
	r.operations[operationType] = op
	return nil
}

func (r *Registry) Get(operationType string) (Operation, error) {
	op, exist := r.operations[operationType]
	if !exist {
		return nil, ErrOperationNotFound
	}
	return op, nil
}