package main

import (
	"errors"
	"fmt"
	"slices"
)

type ResourceManager struct {
	Resources []Resource
}

func (rm *ResourceManager) AddResource(r Resource) error {
	if isNilResource(r) {
		return ErrInvalidResource
	}

	name := r.GetName()

	if name == "" {
		return ErrInvalidName
	}

	_, err := rm.FindResource(name)
	if err == nil {
		return fmt.Errorf(
			"add resource %q: %w",
			name,
			ErrResourceAlreadyExists,
		)
	}

	if !errors.Is(err, ErrResourceNotFound) {
		return fmt.Errorf(
			"check resource %q: %w",
			name,
			err,
		)
	}

	rm.Resources = append(rm.Resources, r)

	return nil
}

func (rm *ResourceManager) ListResources() error {

	for i, _ := range rm.Resources {
		switch v := rm.Resources[i].(type) {
		case *Node:
			fmt.Printf("%s:%s, %s, %s\n", "Node", v.Name, v.Status, v.IP)
		case *Pod:
			fmt.Printf("%s:%s, %s\n", "Pod", v.Name, v.Status)
		default:
			return fmt.Errorf("Unknown %w", ErrResourceNotFound)
		}
	}
	return nil

}

func (rm *ResourceManager) FindResource(name string) (Resource, error) {
	if name == "" {
		return nil, ErrResourceNotFound
	}

	for i, _ := range rm.Resources {
		if rm.Resources[i] == nil {
			return nil, ErrResourceNotFound
		}
		if rm.Resources[i].GetName() == name {
			return rm.Resources[i], nil
		}
	}
	return nil, fmt.Errorf(
		"find resource %q: %w",
		name,
		ErrResourceNotFound,
	)
}

func (rm *ResourceManager) CountResources() int {
	return len(rm.Resources)
}

func (rm *ResourceManager) DeleteResource(name string) error {
	var index int
	// TODO:
	// 1. 检查 name 是否为空
	if name == "" {
		return ErrInvalidName
	}
	// 2. 遍历 Resources
	findResult, err := rm.FindResource(name)
	if err != nil {
		// 6. 找不到则返回包装后的错误
		return fmt.Errorf(
			"not found %q: %w",
			name,
			err,
		)
	}
	// 3. 找到对应资源的索引
	for i, instance := range rm.Resources {
		if findResult == instance {
			index = i
			break
		}
	}

	// 4. 删除 Slice 中的元素
	//rm.Resources = append(
	//	rm.Resources[:index],
	//	rm.Resources[index+1:]...,
	//)
	rm.Resources = slices.Delete(rm.Resources, index, index+1)

	// 5. 返回 nil
	return nil
}

func (rm *ResourceManager) UpdateResourceStatus(name string, status string) error {
	var index int
	if name == "" {
		return ErrInvalidName
	}
	if status == "" {
		return ErrUnsupportedOperation
	}

	// TODO:
	// 1. 查询资源
	findResult, err := rm.FindResource(name)
	// 2. 处理查询错误
	if err != nil {
		return fmt.Errorf(
			"not found %q: %w",
			name,
			err,
		)
	}
	for i, instance := range rm.Resources {
		if findResult == instance {
			index = i
			break
		}
	}
	// 3. 使用类型断言判断是否支持状态修改
	sr, ok := rm.Resources[index].(StatusResource)
	if !ok {
		return ErrUnsupportedOperation
	}
	// 4. 调用 SetStatus
	sr.SetStatus(status)

	// 5. 返回结果
	return nil
}

func isNilResource(r Resource) bool {
	if r == nil {
		return true
	}
	switch v := r.(type) {
	case *Node:
		return v == nil
	case *Pod:
		return v == nil
	default:
		return false
	}
}

func fourPrintln() {
	for i := 0; i < 4; i++ {
		fmt.Println()
	}
}

func checkGetIP(r Resource) string {
	value, ok := r.(*Node)
	if !ok {
		return "current type isn't Node, don't return IP"
	}
	return value.GetIP()
	//switch v := r.(type) {
	//case *Node:
	//        return v.GetIP()
	//case *Pod:
	//        return "pod hasn't IP"
	//default:
	//        return "unkown struct type"
	//}
}
