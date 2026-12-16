package dto

import "pod2/internal/model/basemodel"

type BufferDTO struct {
	BufferList []*basemodel.Buffer `json:"bufferList"`
}
