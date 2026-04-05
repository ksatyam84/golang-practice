// package main

// import (
// 	"encoding/json"
// 	"fmt"
// )

// func flatten(data map[string]interface{}, prefix string, result map[string]interface{}) {
// 	for key, value := range data {
// 		newKey := key
// 		if prefix != "" {
// 			newKey = prefix + "." + key
// 		}

// 		switch v := value.(type) {
// 		case map[string]interface{}:
// 			flatten(v, newKey, result)

// 		case []interface{}:
// 			for i, item := range v {
// 				arrayKey := fmt.Sprintf("%s.%d", newKey, i)

// 				if nestedMap, ok := item.(map[string]interface{}); ok {
// 					flatten(nestedMap, arrayKey, result)
// 				} else {
// 					result[arrayKey] = item
// 				}
// 			}

// 		default:
// 			result[newKey] = v
// 		}
// 	}
// }

// func main() {
// 	jsonStr := `{
// 		"name": "Rashi",
// 		"age": 23,
// 		"address": {
// 			"city": "Delhi",
// 			"pincode": 110001
// 		},
// 		"skills": ["Go", "Java"],
// 		"projects": [
// 			{
// 				"title": "Chat App",
// 				"year": 2024
// 			}
// 		]
// 	}`

// 	var data map[string]interface{}
// 	json.Unmarshal([]byte(jsonStr), &data)

// 	result := make(map[string]interface{})
// 	flatten(data, "", result)

// 	for k, v := range result {
// 		fmt.Println(k, ":", v)
// 	}
// }


package main

import (
	"encoding/json"
	"fmt"
)

func flatten(value interface{}, prefix string, result map[string]interface{}) {
	switch v := value.(type) {

	case map[string]interface{}:
		for key, val := range v {
			newKey := key
			if prefix != "" {
				newKey = prefix + "." + key
			}
			flatten(val, newKey, result)
		}

	case []interface{}:
		for i, item := range v {
			newKey := fmt.Sprintf("%v.%v", prefix, i)
			flatten(item, newKey, result)
		}

	default:
		result[prefix] = v
	}
}

func main() {
	jsonStr := `{
		"name": "Rashi",
		"matrix": [
			[1, 2],
			[3, 4]
		],
		"data": [
			{
				"scores": [10, 20]
			}
		]
	}`

	var data interface{}
	json.Unmarshal([]byte(jsonStr), &data)

	result := make(map[string]interface{})
	flatten(data, "", result)

	for k, v := range result {
		fmt.Println(k, ":", v)
	}
}
