package reflectionHelper

// ref: https://gist.github.com/drewolson/4771479
// https://stackoverflow.com/a/60598827/581476
// https://stackoverflow.com/questions/6395076/using-reflect-how-do-you-set-the-value-of-a-struct-field

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"unsafe"
)

func GetAllFields(typ reflect.Type) []reflect.StructField {
	var fields []reflect.StructField

	if typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}

	for i := 0; i < typ.NumField(); i++ {
		fields = append(fields, typ.Field(i))
	}

	return fields
}

func GetFieldValueByIndex[T any](object T, index int) interface{} {
	return getFieldValue(object, func(val reflect.Value) reflect.Value {
		return val.Field(index)
	})
}

func GetFieldValueByName[T any](object T, name string) interface{} {
	return getFieldValue(object, func(val reflect.Value) reflect.Value {
		return val.FieldByName(name)
	})
}

func getFieldValue[T any](object T, fieldOf func(reflect.Value) reflect.Value) interface{} {
	v := reflect.ValueOf(&object).Elem()

	if v.Kind() == reflect.Pointer {
		field := fieldOf(v.Elem())
		if !field.IsValid() {
			return nil
		}

		return GetFieldValue(field).Interface()
	}

	if v.Kind() != reflect.Struct {
		return nil
	}

	field := fieldOf(v)
	if !field.IsValid() {
		return nil
	}

	if field.CanInterface() {
		return field.Interface()
	}

	rs2 := reflect.New(v.Type()).Elem()
	rs2.Set(v)

	return GetFieldValue(fieldOf(rs2)).Interface()
}

func SetFieldValueByIndex[T any](object T, index int, value interface{}) {
	setFieldValue(object, func(val reflect.Value) reflect.Value {
		return val.Field(index)
	}, value)
}

func SetFieldValueByName[T any](object T, name string, value interface{}) {
	setFieldValue(object, func(val reflect.Value) reflect.Value {
		return val.FieldByName(name)
	}, value)
}

// setFieldValue writes through the reflected object, so the settable path needs no reassignment of object.
func setFieldValue[T any](object T, fieldOf func(reflect.Value) reflect.Value, value interface{}) {
	v := reflect.ValueOf(&object).Elem()

	if v.Kind() == reflect.Pointer {
		field := fieldOf(v.Elem())
		if !field.IsValid() {
			return
		}

		SetFieldValue(field, value)

		return
	}

	if v.Kind() != reflect.Struct {
		return
	}

	field := fieldOf(v)
	if !field.IsValid() {
		return
	}

	if field.CanInterface() && field.CanAddr() && field.CanSet() {
		field.Set(reflect.ValueOf(value))

		return
	}

	rs2 := reflect.New(v.Type()).Elem()
	rs2.Set(v)

	SetFieldValue(fieldOf(rs2), value)
}

func GetFieldValue(field reflect.Value) reflect.Value {
	if field.CanInterface() {
		return field
	}

	// for all unexported fields (private)
	return reflect.NewAt(field.Type(), unsafe.Pointer(field.UnsafeAddr())).Elem()
}

func SetFieldValue(field reflect.Value, value interface{}) {
	if field.CanInterface() && field.CanAddr() && field.CanSet() {
		field.Set(reflect.ValueOf(value))
	} else {
		// for all unexported fields (private)
		reflect.NewAt(field.Type(), unsafe.Pointer(field.UnsafeAddr())).
			Elem().
			Set(reflect.ValueOf(value))
	}
}

func GetFieldValueFromMethodAndObject[T interface{}](object T, name string) reflect.Value {
	v := reflect.ValueOf(&object).Elem()

	return callMethodByName(v, name)
}

func GetFieldValueFromMethodAndReflectValue(val reflect.Value, name string) reflect.Value {
	return callMethodByName(val, name)
}

func callMethodByName(val reflect.Value, name string) reflect.Value {
	if val.Kind() == reflect.Pointer {
		method := val.MethodByName(name)
		if method.Kind() != reflect.Func {
			return reflect.Value{}
		}

		return method.Call(nil)[0]
	}

	if val.Kind() != reflect.Struct {
		return reflect.Value{}
	}

	method := val.MethodByName(name)
	if method.Kind() == reflect.Func {
		return method.Call(nil)[0]
	}

	// https://www.geeksforgeeks.org/reflect-addr-function-in-golang-with-examples/
	return val.Addr().MethodByName(name).Call(nil)[0]
}

func SetValue[T any](data T, value interface{}) {
	var inputValue reflect.Value
	if reflect.ValueOf(data).Kind() == reflect.Pointer {
		inputValue = reflect.ValueOf(data).Elem()
	} else {
		inputValue = reflect.ValueOf(data)
	}

	valueReflect := reflect.ValueOf(value)
	if valueReflect.Kind() == reflect.Pointer {
		inputValue.Set(valueReflect.Elem())
	} else {
		inputValue.Set(valueReflect)
	}
}

func ObjectTypePath(obj any) string {
	objType := reflect.TypeOf(obj).Elem()
	path := fmt.Sprintf("%s.%s", objType.PkgPath(), objType.Name())

	return path
}

func TypePath[T any]() string {
	var msg T

	return ObjectTypePath(msg)
}

func MethodPath(f interface{}) string {
	pointerName := runtime.FuncForPC(reflect.ValueOf(f).Pointer()).Name()
	lastSlashIdx := strings.LastIndex(pointerName, "/")

	methodPath := pointerName[lastSlashIdx+1:]
	if methodPath[len(methodPath)-3:] == "-fm" {
		methodPath = methodPath[:len(methodPath)-3]
	}

	methodPath = strings.ReplaceAll(methodPath, ".", ":")
	methodPath = strings.ReplaceAll(methodPath, "(", "")
	methodPath = strings.ReplaceAll(methodPath, ")", "")
	methodPath = strings.ReplaceAll(methodPath, "*", "")

	return methodPath
}
