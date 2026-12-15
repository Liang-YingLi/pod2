package dto

import "pod2/db/model/basemodel"

type BufferDTO struct {
	BufferList []*basemodel.Buffer `json:"bufferList"`
}
