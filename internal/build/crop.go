package build

// CropStage identifies the visual/gameplay stage of planted farmland.
type CropStage uint8

const (
	// CropGrowing is the young green stage (生长中).
	CropGrowing CropStage = iota
	// CropFull is the tall, fully grown green-gold stage (大成).
	CropFull
	// CropHarvest is the ripe golden harvest-ready stage (收获).
	CropHarvest
	// CropWithered is the dry, drooping, sparse stage (枯萎).
	CropWithered
)

func (s CropStage) String() string {
	switch s {
	case CropGrowing:
		return "growing"
	case CropFull:
		return "full"
	case CropHarvest:
		return "harvest"
	case CropWithered:
		return "withered"
	default:
		return "crop"
	}
}
