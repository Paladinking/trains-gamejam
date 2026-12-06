package models



type Train struct {
	Parts []Vec2 `json:"parts"`
	HeadDirection Direction `json:"head"`
	TailDirection Direction `json:"tail"`
	Player string `json:"player"`
}


func NewTrain(head Vec2, dir Direction, length uint,
			  player string) *Train {
	var parts = []Vec2{head}

	for range(length - 1) {
		head = head.MoveDirection(opposite_direction[dir])
		parts = append(parts, head)
	}
	return &Train{
		Parts: parts, HeadDirection: dir, 
		TailDirection: opposite_direction[dir],
		Player: player,
	}
}

func (self *Train) MoveTrain(new_dir Direction) {
	var p = self.Parts[0].MoveDirection(self.HeadDirection)

	if len(self.Parts) < 2 {
		self.TailDirection = self.HeadDirection
	} else {
		self.TailDirection = PosToDir(self.Parts[len(self.Parts) - 2],
									  self.Parts[len(self.Parts) - 1])
	}

	for  ix, part := range self.Parts {
		self.Parts[ix] = p
		p = part
	}
	self.HeadDirection = new_dir
}
