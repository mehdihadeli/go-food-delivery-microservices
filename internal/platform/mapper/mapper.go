// Ref: https://github.com/erni27/mapper/
// https://github.com/alexsem80/go-mapper

package mapper

import (
	"fmt"
	"reflect"

	"emperror.dev/errors"
	"github.com/ahmetb/go-linq/v3"
	"github.com/iancoleman/strcase"
	defaultLogger "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/defaultlogger"
	reflectionHelper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/reflectionhelper"
)

var (
	// ErrNilFunction is the error returned by CreateCustomMap or CreateMapWith
	// if a nil function is passed to the method.
	ErrNilFunction = errors.New("mapper: nil function")
	// ErrMapNotExist is the error returned by the Map method
	// if a map for given types does not exist.
	ErrMapNotExist = errors.New("mapper: map does not exist")
	// ErrMapAlreadyExists is the error returned by one of the CreateMap method
	// if a given map already exists. Mapper does not allow to override MapFunc.
	ErrMapAlreadyExists = errors.New("mapper: map already exists")
	// ErrUnsupportedMap is the error returned by CreateMap or CreateMapWith
	// if a source - destination mapping is not supported. The mapping is supported only for
	// structs to structs with at least one exported field by a src side which corresponds to a dst field.
	ErrUnsupportedMap = errors.New("mapper: unsupported map")
	// ErrUnexpectedMapResult is returned by Map when a registered map function returns a value of an unexpected type.
	ErrUnexpectedMapResult = errors.New("mapper: unexpected map result type")
)

const (
	SrcKeyIndex = iota
	DestKeyIndex
)

type mappingsEntry struct {
	SourceType      reflect.Type
	DestinationType reflect.Type
}

type typeMeta struct {
	keysToTags map[string]string
	tagsToKeys map[string]string
}

type MapFunc[TSrc any, TDst any] func(TSrc) TDst

// Mapper holds the mapping profiles and custom map functions registered for it.
type Mapper struct {
	profiles map[string][][2]string
	maps     map[mappingsEntry]interface{}
	config   *Config
}

func NewMapper() *Mapper {
	return &Mapper{
		profiles: map[string][][2]string{},
		maps:     map[mappingsEntry]interface{}{},
		config:   &Config{MapUnexportedFields: false},
	}
}

func (m *Mapper) Configure(config *Config) {
	m.config = config
}

func (m *Mapper) ClearMappings() {
	m.profiles = map[string][][2]string{}
	m.maps = map[mappingsEntry]interface{}{}
}

func CreateMap[TSrc, TDst any](m *Mapper) error {
	srcType := reflect.TypeOf((*TSrc)(nil)).Elem()
	desType := reflect.TypeOf((*TDst)(nil)).Elem()

	if isUnsupportedMapType(srcType) || isUnsupportedMapType(desType) {
		return ErrUnsupportedMap
	}

	if err := m.registerMapKeys(srcType, desType); err != nil {
		return err
	}

	m.configProfile(derefStructType(srcType), derefStructType(desType))

	return nil
}

func isUnsupportedMapType(t reflect.Type) bool {
	return t.Kind() == reflect.Pointer && t.Elem().Kind() != reflect.Struct
}

func derefStructType(t reflect.Type) reflect.Type {
	if t.Kind() == reflect.Pointer && t.Elem().Kind() == reflect.Struct {
		return t.Elem()
	}

	return t
}

// registerMapKeys reserves the map entries for the given types and their pointer counterparts.
func (m *Mapper) registerMapKeys(srcType, desType reflect.Type) error {
	keys := mapKeysFor(srcType, desType)

	for _, k := range keys {
		if _, ok := m.maps[k]; ok {
			return ErrMapAlreadyExists
		}
	}

	for _, k := range keys {
		m.maps[k] = nil
	}

	return nil
}

func mapKeysFor(srcType, desType reflect.Type) [2]mappingsEntry {
	if srcType.Kind() == reflect.Pointer && srcType.Elem().Kind() == reflect.Struct {
		return [2]mappingsEntry{
			{SourceType: srcType.Elem(), DestinationType: desType.Elem()},
			{SourceType: srcType, DestinationType: desType},
		}
	}

	return [2]mappingsEntry{
		{SourceType: srcType, DestinationType: desType},
		{SourceType: reflect.New(srcType).Type(), DestinationType: reflect.New(desType).Type()},
	}
}

func CreateCustomMap[TSrc, TDst any](m *Mapper, fn MapFunc[TSrc, TDst]) error {
	if fn == nil {
		return ErrNilFunction
	}

	srcType := reflect.TypeOf((*TSrc)(nil)).Elem()
	desType := reflect.TypeOf((*TDst)(nil)).Elem()

	if isUnsupportedMapType(srcType) || isUnsupportedMapType(desType) {
		return ErrUnsupportedMap
	}

	k := mappingsEntry{SourceType: srcType, DestinationType: desType}
	if _, ok := m.maps[k]; ok {
		return ErrMapAlreadyExists
	}

	m.maps[k] = fn

	return nil
}

func Map[TDes, TSrc any](m *Mapper, src TSrc) (TDes, error) {
	if reflect.ValueOf(src).IsZero() {
		return *new(TDes), nil
	}

	var des TDes

	srcType, srcIsCollection := unwrapCollectionType(reflect.TypeOf(src))
	desType, desIsCollection := unwrapCollectionType(reflect.TypeOf(des))

	k := mappingsEntry{SourceType: srcType, DestinationType: desType}

	fn, ok := m.maps[k]
	if !ok {
		return *new(TDes), ErrMapNotExist
	}

	if fn != nil {
		return applyMapFunc[TDes](fn, src, desIsCollection && srcIsCollection)
	}

	m.processValues(reflect.ValueOf(src), reflect.ValueOf(&des).Elem())

	return des, nil
}

func unwrapCollectionType(t reflect.Type) (reflect.Type, bool) {
	isCollection := t.Kind() == reflect.Array ||
		(t.Kind() == reflect.Pointer && t.Elem().Kind() == reflect.Array) ||
		t.Kind() == reflect.Slice ||
		(t.Kind() == reflect.Pointer && t.Elem().Kind() == reflect.Slice)

	if isCollection {
		return t.Elem(), true
	}

	return t, false
}

func applyMapFunc[TDes any](fn, src any, isCollection bool) (TDes, error) {
	fnReflect := reflect.ValueOf(fn)

	if isCollection {
		var des TDes
		linq.From(src).Select(func(x interface{}) interface{} {
			return fnReflect.Call([]reflect.Value{reflect.ValueOf(x)})[0].Interface()
		}).ToSlice(&des)

		return des, nil
	}

	result, ok := fnReflect.Call([]reflect.Value{reflect.ValueOf(src)})[0].Interface().(TDes)
	if !ok {
		return *new(TDes), ErrUnexpectedMapResult
	}

	return result, nil
}

func (m *Mapper) configProfile(srcType, destType reflect.Type) {
	logIfNotStruct(srcType)
	logIfNotStruct(destType)

	// get types metadata
	srcMeta := getTypeMeta(srcType)
	destMeta := getTypeMeta(destType)

	// profile is slice of src and dest structs fields names
	profile := matchStructFields(srcMeta, destMeta)

	for _, method := range getTypeMethods(srcType) {
		if _, ok := destMeta.keysToTags[method]; ok {
			profile = append(profile, [2]string{method, method})
		}
	}

	// save profile with unique srcKey for provided types
	m.profiles[getProfileKey(srcType, destType)] = profile
}

// logIfNotStruct logs an error for non-struct types, which are skipped by the profile.
func logIfNotStruct(t reflect.Type) {
	if t.Kind() != reflect.Struct {
		defaultLogger.GetLogger().Errorf(
			"expected reflect.Struct kind for type %s, but got %s",
			t.String(),
			t.Kind().String(),
		)
	}
}

func matchStructFields(srcMeta, destMeta typeMeta) [][2]string {
	var profile [][2]string

	for srcKey, srcTag := range srcMeta.keysToTags {
		profile = append(profile, matchStructField(srcKey, srcTag, destMeta)...)
	}

	return profile
}

func matchStructField(srcKey, srcTag string, destMeta typeMeta) [][2]string {
	var pairs [][2]string

	if _, ok := destMeta.keysToTags[strcase.ToCamel(srcKey)]; ok {
		pairs = append(pairs, [2]string{srcKey, strcase.ToCamel(srcKey)})
	}

	// case src key equals dest key
	if _, ok := destMeta.keysToTags[srcKey]; ok {
		return append(pairs, [2]string{srcKey, srcKey})
	}

	// case src key equals dest tag
	if destKey, ok := destMeta.tagsToKeys[srcKey]; ok {
		return append(pairs, [2]string{srcKey, destKey})
	}

	// case src tag equals dest key
	if _, ok := destMeta.keysToTags[srcTag]; ok {
		return append(pairs, [2]string{srcKey, srcTag})
	}

	// case src tag equals dest tag
	if destKey, ok := destMeta.tagsToKeys[srcTag]; ok {
		return append(pairs, [2]string{srcKey, destKey})
	}

	return pairs
}

func getProfileKey(srcType, destType reflect.Type) string {
	return fmt.Sprintf("%s_%s", srcType.Name(), destType.Name())
}

func getTypeMeta(val reflect.Type) typeMeta {
	fieldsNum := val.NumField()

	keysToTags := make(map[string]string)
	tagsToKeys := make(map[string]string)

	for i := 0; i < fieldsNum; i++ {
		field := val.Field(i)
		fieldName := field.Name
		fieldTag := field.Tag.Get("mapper")

		keysToTags[fieldName] = fieldTag
		if fieldTag != "" {
			tagsToKeys[fieldTag] = fieldName
		}
	}

	return typeMeta{
		keysToTags: keysToTags,
		tagsToKeys: tagsToKeys,
	}
}

func getTypeMethods(val reflect.Type) []string {
	methodsNum := val.NumMethod()

	var keys []string

	for i := 0; i < methodsNum; i++ {
		methodName := val.Method(i).Name
		keys = append(keys, methodName)
	}

	return keys
}

// mapStructs func perform structs casts.
func (m *Mapper) mapStructs(src, dest reflect.Value) {
	// get values types
	// if types or their slices were not registered - abort
	profile, ok := m.profiles[getProfileKey(src.Type(), dest.Type())]
	if !ok {
		defaultLogger.GetLogger().Errorf(
			"no conversion specified for types %s and %s",
			src.Type().String(),
			dest.Type().String(),
		)

		return
	}

	// iterate over struct fields and map values
	for _, keys := range profile {
		destinationField := dest.FieldByName(keys[DestKeyIndex])
		sourceField := src.FieldByName(keys[SrcKeyIndex])

		sourceFieldValue := m.resolveSourceFieldValue(src, sourceField, keys[SrcKeyIndex])
		m.processValues(sourceFieldValue, destinationField)
	}
}

// resolveSourceFieldValue returns the value of the source field, or of the source method (property) with the same name
// such as `ID()` when there is no matching source field.
func (m *Mapper) resolveSourceFieldValue(src, sourceField reflect.Value, srcKey string) reflect.Value {
	if sourceField.Kind() == reflect.Invalid {
		return reflectionHelper.GetFieldValueFromMethodAndReflectValue(src.Addr(), strcase.ToCamel(srcKey))
	}

	if !sourceField.CanInterface() {
		if m.config.MapUnexportedFields {
			return reflectionHelper.GetFieldValue(sourceField)
		}

		// for getting pointer for non-pointer struct we can use reflect.Addr() for calling pointer receivers properties
		return reflectionHelper.GetFieldValueFromMethodAndReflectValue(src.Addr(), strcase.ToCamel(srcKey))
	}

	if m.config.MapUnexportedFields {
		return reflectionHelper.GetFieldValue(sourceField)
	}

	return sourceField
}

// mapSlices func perform slices casts.
func (m *Mapper) mapSlices(src, dest reflect.Value) {
	// Make dest slice
	dest.Set(reflect.MakeSlice(dest.Type(), src.Len(), src.Cap()))

	// Get each element of slice
	// process values mapping
	for i := 0; i < src.Len(); i++ {
		srcVal := src.Index(i)
		destVal := dest.Index(i)

		m.processValues(srcVal, destVal)
	}
}

// mapPointers func perform pointers casts.
func (m *Mapper) mapPointers(src, dest reflect.Value) {
	// create new struct from provided dest type
	val := reflect.New(dest.Type().Elem()).Elem()

	m.processValues(src.Elem(), val)

	// assign address of instantiated struct to destination
	dest.Set(val.Addr())
}

// mapMaps func perform maps casts.
func (m *Mapper) mapMaps(src, dest reflect.Value) {
	// Make dest map
	dest.Set(reflect.MakeMapWithSize(dest.Type(), src.Len()))

	// Get each element of map as key-values
	// process keys and values mapping and update dest map
	srcMapIter := src.MapRange()
	destMapIter := dest.MapRange()

	for destMapIter.Next() && srcMapIter.Next() {
		destKey := reflect.New(destMapIter.Key().Type()).Elem()
		destValue := reflect.New(destMapIter.Value().Type()).Elem()

		m.processValues(srcMapIter.Key(), destKey)
		m.processValues(srcMapIter.Value(), destValue)

		dest.SetMapIndex(destKey, destValue)
	}
}

func (m *Mapper) processValues(src, dest reflect.Value) {
	// if src of dest is an interface - get underlying type
	if src.Kind() == reflect.Interface {
		src = src.Elem()
	}

	if dest.Kind() == reflect.Interface {
		dest = dest.Elem()
	}

	// get provided values' kinds
	srcKind := src.Kind()
	destKind := dest.Kind()

	// skip invalid kinds
	if srcKind == reflect.Invalid || destKind == reflect.Invalid {
		return
	}

	// dynamic cast between different kinds is not supported yet, maybe with Mapper extensions
	if srcKind != destKind {
		return
	}

	// if types are equal set dest value
	if src.Type() == dest.Type() {
		reflectionHelper.SetFieldValue(dest, src.Interface())

		return
	}

	m.mapByKind(src, dest)
}

// mapByKind chooses the mapping function for the source kind, or sets the dest value directly.
func (m *Mapper) mapByKind(src, dest reflect.Value) {
	switch src.Kind() {
	case reflect.Struct:
		m.mapStructs(src, dest)
	case reflect.Slice:
		m.mapSlices(src, dest)
	case reflect.Map:
		m.mapMaps(src, dest)
	case reflect.Pointer:
		m.mapPointers(src, dest)
	case reflect.Invalid, reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128,
		reflect.Array, reflect.Chan, reflect.Func, reflect.Interface,
		reflect.String, reflect.UnsafePointer:
		dest.Set(src)
	}
}
