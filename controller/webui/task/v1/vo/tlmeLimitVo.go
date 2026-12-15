package vo

type TimeLimitVo struct {
	TimeLimitForAgvMoving        string `json:"timeLimitForAgvMoving"`
	TimeLimitForDocking          string `json:"timeLimitForDocking"`
	TimeLimitForRawAndDispatched string `json:"timeLimitForRawAndDispatched"`
	TimeLimitForAGVRecover       string `json:"timeLimitForAGVRecover"`
}
