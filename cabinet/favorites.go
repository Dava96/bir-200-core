package cabinet

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

// FavoritesKey identifies the cabinet favorites table.
const FavoritesKey = "CABINFO%COM"

// FavoriteCount is the number of positions in the favorites table.
const FavoriteCount = 337

// Favorites holds the backup block containing one favorite flag per cabinet position.
type Favorites map[string][]string

// Favorite reports whether the zero-based cabinet position is marked as a favorite.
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

// SetFavorite updates the flag at a zero-based cabinet position in the existing table.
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
