package reflectionHelper

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

// ref: https://gist.github.com/drewolson/4771479
// https://stackoverflow.com/a/60598827/581476

const testPersonName = "John"

type PersonPublic struct {
	Name string
	Age  int
}

type PersonPrivate struct {
	name string
	age  int
}

func (p *PersonPrivate) Name() string {
	return p.name
}

func (p *PersonPrivate) Age() int {
	return p.age
}

func Test_Field_Values_For_Exported_Fields_And_Addressable_Struct(t *testing.T) {
	t.Parallel()

	p := &PersonPublic{Name: testPersonName, Age: 30}

	assert.Equal(t, testPersonName, GetFieldValueByIndex(p, 0))
	assert.Equal(t, 30, GetFieldValueByIndex(p, 1))
}

func Test_Field_Values_For_Exported_Fields_And_UnAddressable_Struct(t *testing.T) {
	t.Parallel()

	p := PersonPublic{Name: testPersonName, Age: 30}

	assert.Equal(t, testPersonName, GetFieldValueByIndex(p, 0))
	assert.Equal(t, 30, GetFieldValueByIndex(p, 1))
}

func Test_Field_Values_For_UnExported_Fields_And_Addressable_Struct(t *testing.T) {
	t.Parallel()

	p := &PersonPrivate{name: testPersonName, age: 30}

	assert.Equal(t, testPersonName, GetFieldValueByIndex(p, 0))
	assert.Equal(t, 30, GetFieldValueByIndex(p, 1))
}

func Test_Field_Values_For_UnExported_Fields_And_UnAddressable_Struct(t *testing.T) {
	t.Parallel()

	p := PersonPrivate{name: testPersonName, age: 30}

	assert.Equal(t, testPersonName, GetFieldValueByIndex(p, 0))
	assert.Equal(t, 30, GetFieldValueByIndex(p, 1))
}

func Test_Set_Field_Value_For_Exported_Fields_And_Addressable_Struct(t *testing.T) {
	t.Parallel()

	p := &PersonPublic{}

	SetFieldValueByIndex(p, 0, testPersonName)
	SetFieldValueByIndex(p, 1, 20)

	assert.Equal(t, testPersonName, p.Name)
	assert.Equal(t, 20, p.Age)
}

func Test_Set_Field_Value_For_Exported_Fields_And_UnAddressable_Struct(t *testing.T) {
	t.Parallel()

	p := PersonPublic{}

	SetFieldValueByIndex(&p, 0, testPersonName)
	SetFieldValueByIndex(&p, 1, 20)

	assert.Equal(t, testPersonName, p.Name)
	assert.Equal(t, 20, p.Age)
}

func Test_Set_Field_Value_For_UnExported_Fields_And_Addressable_Struct(t *testing.T) {
	t.Parallel()

	p := &PersonPrivate{}

	SetFieldValueByIndex(p, 0, testPersonName)
	SetFieldValueByIndex(p, 1, 20)

	assert.Equal(t, testPersonName, p.name)
	assert.Equal(t, 20, p.age)
}

func Test_Set_Field_Value_For_UnExported_Fields_And_UnAddressable_Struct(t *testing.T) {
	t.Parallel()

	p := PersonPrivate{}

	SetFieldValueByIndex(&p, 0, testPersonName)
	SetFieldValueByIndex(&p, 1, 20)

	assert.Equal(t, testPersonName, p.name)
	assert.Equal(t, 20, p.age)
}

func Test_Get_Field_Value_For_Exported_Fields_And_Addressable_Struct(t *testing.T) {
	t.Parallel()

	p := &PersonPublic{Name: testPersonName, Age: 20}

	// field by name only work on struct not pointer type so we should get Elem()
	v := reflect.ValueOf(p).Elem()
	name := GetFieldValue(v.FieldByName("ShortTypeName")).Interface()
	age := GetFieldValue(v.FieldByName("Age")).Interface()

	assert.Equal(t, testPersonName, name)
	assert.Equal(t, 20, age)
}

func Test_Get_Field_Value_For_UnExported_Fields_And_Addressable_Struct(t *testing.T) {
	t.Parallel()

	p := &PersonPrivate{name: testPersonName, age: 30}

	// field by name only work on struct not pointer type so we should get Elem()
	v := reflect.ValueOf(p).Elem()
	name := GetFieldValue(v.FieldByName("name")).Interface()
	age := GetFieldValue(v.FieldByName("age")).Interface()

	assert.Equal(t, testPersonName, name)
	assert.Equal(t, 30, age)
}

func Test_Get_Field_Value_For_Exported_Fields_And_UnAddressable_Struct(t *testing.T) {
	t.Parallel()

	p := PersonPublic{Name: testPersonName, Age: 20}

	// field by name only work on struct not pointer type so we should get Elem()
	v := reflect.ValueOf(&p).Elem()
	name := GetFieldValue(v.FieldByName("ShortTypeName")).Interface()
	age := GetFieldValue(v.FieldByName("Age")).Interface()

	assert.Equal(t, testPersonName, name)
	assert.Equal(t, 20, age)
}

func Test_Get_Field_Value_For_UnExported_Fields_And_UnAddressable_Struct(t *testing.T) {
	t.Parallel()

	p := PersonPrivate{name: testPersonName, age: 20}

	// field by name only work on struct not pointer type so we should get Elem()
	v := reflect.ValueOf(&p).Elem()
	name := GetFieldValue(v.FieldByName("name")).Interface()
	age := GetFieldValue(v.FieldByName("age")).Interface()

	assert.Equal(t, testPersonName, name)
	assert.Equal(t, 20, age)
}

func Test_Set_Field_For_Exported_Fields_And_Addressable_Struct(t *testing.T) {
	t.Parallel()

	p := &PersonPublic{}

	// field by name only work on struct not pointer type so we should get Elem()
	v := reflect.ValueOf(p).Elem()
	name := GetFieldValue(v.FieldByName("ShortTypeName"))
	age := GetFieldValue(v.FieldByName("Age"))

	SetFieldValue(name, testPersonName)
	SetFieldValue(age, 20)

	assert.Equal(t, testPersonName, name.Interface())
	assert.Equal(t, 20, age.Interface())
}

func Test_Set_Field_For_UnExported_Fields_And_Addressable_Struct(t *testing.T) {
	t.Parallel()

	p := &PersonPrivate{}

	// field by name only work on struct not pointer type so we should get Elem()
	v := reflect.ValueOf(p).Elem()
	name := GetFieldValue(v.FieldByName("name"))
	age := GetFieldValue(v.FieldByName("age"))

	SetFieldValue(name, testPersonName)
	SetFieldValue(age, 20)

	assert.Equal(t, testPersonName, name.Interface())
	assert.Equal(t, 20, age.Interface())
}

func Test_Set_Field_For_Exported_Fields_And_UnAddressable_Struct(t *testing.T) {
	t.Parallel()

	p := PersonPublic{}

	// field by name only work on struct not pointer type so we should get Elem()
	v := reflect.ValueOf(&p).Elem()
	name := GetFieldValue(v.FieldByName("ShortTypeName"))
	age := GetFieldValue(v.FieldByName("Age"))

	SetFieldValue(name, testPersonName)
	SetFieldValue(age, 20)

	assert.Equal(t, testPersonName, name.Interface())
	assert.Equal(t, 20, age.Interface())
}

func Test_Set_Field_For_UnExported_Fields_And_UnAddressable_Struct(t *testing.T) {
	t.Parallel()

	p := PersonPrivate{}

	// field by name only work on struct not pointer type so we should get Elem()
	v := reflect.ValueOf(&p).Elem()
	name := GetFieldValue(v.FieldByName("name"))
	age := GetFieldValue(v.FieldByName("age"))

	SetFieldValue(name, testPersonName)
	SetFieldValue(age, 20)

	assert.Equal(t, testPersonName, name.Interface())
	assert.Equal(t, 20, age.Interface())
}

func Test_Get_Unexported_Field_From_Method_And_Addressable_Struct(t *testing.T) {
	t.Parallel()

	p := &PersonPrivate{name: testPersonName, age: 20}
	name := GetFieldValueFromMethodAndObject(p, "ShortTypeName")

	assert.Equal(t, testPersonName, name.Interface())
}

func Test_Get_Unexported_Field_From_Method_And_UnAddressable_Struct(t *testing.T) {
	t.Parallel()

	p := PersonPrivate{name: testPersonName, age: 20}
	name := GetFieldValueFromMethodAndObject(p, "ShortTypeName")

	assert.Equal(t, testPersonName, name.Interface())
}

func Test_Convert_NoPointer_Type_To_Pointer_Type_With_Addr(t *testing.T) {
	t.Parallel()

	// https://www.geeksforgeeks.org/reflect-addr-function-in-golang-with-examples/
	p := PersonPrivate{name: testPersonName, age: 20}
	v := reflect.ValueOf(&p).Elem()
	pointerType := v.Addr()
	name := pointerType.MethodByName("ShortTypeName").Call(nil)[0].Interface()
	age := pointerType.MethodByName("Age").Call(nil)[0].Interface()

	assert.Equal(t, testPersonName, name)
	assert.Equal(t, 20, age)
}
