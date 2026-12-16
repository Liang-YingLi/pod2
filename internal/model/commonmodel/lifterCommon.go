package commonmodel

// {
//     "reqCode":      "",
//     "reqTime":      "",

// 	"deviceType":   "03",	// 固定了的
// 	"deviceId":     "01",	// 01~03

//     // 固定一个字典
// 	 "param":{
//         "portId":		"0301FD1", 		// 哪个料口？
// 	    "loadType":		"1", 			// 1：lifter下料、 2：lifter上料
// 	    "taskCall":		"1" 			// 1:一层料  2:两层料
//      },
// }

type LifterCall struct {
	PortID       string `json:"portId"`       // 哪个料口？
	LoadType     string `json:"loadType"`     // 1：lifter下料、 2：lifter上料
	CallFloor    string `json:"callFloor"`    // 叫几层料？1:一层料  2:两层料
	MaterialType string `json:"materialType"` //叫什么料? valcon ,umbriel ,mix,None(要与其他None大小写对应1)
}
