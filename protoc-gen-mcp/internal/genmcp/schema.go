package genmcp

import (
	"encoding/json"

	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/go-core-stack/grpc-core/internal/descriptor"
)

func buildMessageSchema(msg *descriptor.Message) (string, error) {
	schema := map[string]any{
		"type":       "object",
		"properties": map[string]any{},
	}

	props := schema["properties"].(map[string]any)

	for _, field := range msg.Fields {
		propSchema := buildFieldSchema(field)
		if propSchema == nil {
			continue
		}
		props[field.GetName()] = propSchema
	}

	payload, err := json.Marshal(schema)
	if err != nil {
		return "", err
	}
	return string(payload), nil
}

func buildFieldSchema(field *descriptor.Field) map[string]any {
	schema := map[string]any{}

	switch field.GetType() {
	case descriptorpb.FieldDescriptorProto_TYPE_STRING:
		schema["type"] = "string"
	case descriptorpb.FieldDescriptorProto_TYPE_BOOL:
		schema["type"] = "boolean"
	case descriptorpb.FieldDescriptorProto_TYPE_BYTES:
		schema["type"] = "string"
		schema["contentEncoding"] = "base64"
	case descriptorpb.FieldDescriptorProto_TYPE_DOUBLE,
		descriptorpb.FieldDescriptorProto_TYPE_FLOAT:
		schema["type"] = "number"
	case descriptorpb.FieldDescriptorProto_TYPE_INT32,
		descriptorpb.FieldDescriptorProto_TYPE_SINT32,
		descriptorpb.FieldDescriptorProto_TYPE_SFIXED32,
		descriptorpb.FieldDescriptorProto_TYPE_UINT32,
		descriptorpb.FieldDescriptorProto_TYPE_FIXED32,
		descriptorpb.FieldDescriptorProto_TYPE_INT64,
		descriptorpb.FieldDescriptorProto_TYPE_SINT64,
		descriptorpb.FieldDescriptorProto_TYPE_SFIXED64,
		descriptorpb.FieldDescriptorProto_TYPE_UINT64,
		descriptorpb.FieldDescriptorProto_TYPE_FIXED64:
		schema["type"] = "integer"
	case descriptorpb.FieldDescriptorProto_TYPE_ENUM:
		schema["type"] = "string"
	case descriptorpb.FieldDescriptorProto_TYPE_MESSAGE,
		descriptorpb.FieldDescriptorProto_TYPE_GROUP:
		if field.FieldMessage != nil && field.FieldMessage.GetOptions().GetMapEntry() {
			return buildMapSchema(field)
		}
		schema["type"] = "object"
	default:
		schema["type"] = "string"
	}

	if field.GetLabel() == descriptorpb.FieldDescriptorProto_LABEL_REPEATED && !isMapField(field) {
		return map[string]any{
			"type":  "array",
			"items": schema,
		}
	}

	return schema
}

func isMapField(field *descriptor.Field) bool {
	return field.GetType() == descriptorpb.FieldDescriptorProto_TYPE_MESSAGE &&
		field.FieldMessage != nil &&
		field.FieldMessage.GetOptions().GetMapEntry()
}

func buildMapSchema(field *descriptor.Field) map[string]any {
	if field.FieldMessage == nil {
		return map[string]any{"type": "object"}
	}

	var valueField *descriptor.Field
	for _, f := range field.FieldMessage.Fields {
		if f.GetName() == "value" {
			valueField = f
			break
		}
	}
	if valueField == nil {
		return map[string]any{"type": "object"}
	}

	valueSchema := buildFieldSchema(valueField)
	if valueSchema == nil {
		valueSchema = map[string]any{"type": "string"}
	}

	return map[string]any{
		"type":                 "object",
		"additionalProperties": valueSchema,
	}
}
