package cabinet

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

const FavoritesKey = "CABINFO%COM"
const FavoriteCount = 337

type Favorites map[string][]string

func (f Favorites) Favorite(position int) (bool, error) {
	if position < 0 || position >= FavoriteCount {
		return false, fmt.Errorf("invalid cabinet position %d", position)
	}
	v, err := hexbyte.ReadValue(f[FavoritesKey], position, hexbyte.ByteWidth)
	if err != nil {
		return false, err
	}
	if v > 1 {
		return false, fmt.Errorf("invalid favorite flag %d", v)
	}
	return v == 1, nil
}
func (f Favorites) SetFavorite(position int, enabled bool) error {
	if position < 0 || position >= FavoriteCount {
		return fmt.Errorf("invalid cabinet position %d", position)
	}
	var value byte
	if enabled {
		value = 1
	}
	return hexbyte.WriteValue(f[FavoritesKey], position, hexbyte.ByteWidth, value)
}
