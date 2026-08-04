package pkg

func toBinaryDataMap(binaryData map[string][]byte) map[string]interface{} {
	if binaryData == nil {
		return nil
	}
	result := make(map[string]interface{}, len(binaryData))
	for k, v := range binaryData {
		result[k] = string(v)
	}
	return result
}

func toDataMap(data map[string][]byte) map[string]interface{} {
	if data == nil {
		return nil
	}
	result := make(map[string]interface{}, len(data))
	for k, v := range data {
		result[k] = string(v)
	}
	return result
}
