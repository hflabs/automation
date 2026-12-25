package confluence

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAttachmentVersionWhen(t *testing.T) {
	want := time.Date(2014, 3, 10, 12, 14, 35, 31000000, time.UTC)
	tests := []struct {
		name    string
		value   string
		want    time.Time
		wantErr bool
	}{
		{"1. Смещение без двоеточия из примера Confluence Server", `"2014-03-10T23:14:35.031+1100"`, want, false},
		{"2. Смещение с двоеточием", `"2014-03-10T15:14:35.031+03:00"`, want, false},
		{"3. Время в UTC", `"2014-03-10T12:14:35.031Z"`, want, false},
		{"4. Нет даты", `null`, time.Time{}, false},
		{"5. Пустая строка", `""`, time.Time{}, false},
		{"6. Некорректная дата", `"bad-date"`, time.Time{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var attachment Attachment
			err := json.Unmarshal([]byte(`{"version":{"when":`+tt.value+`}}`), &attachment)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, attachment.Version.When.UTC())
		})
	}
}
