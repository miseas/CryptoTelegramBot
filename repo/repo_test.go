package repo

import "testing"

func useTempDB(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	Start_db()
	Create_tables()
}

func TestInsertAndReadNotifications(t *testing.T) {
	useTempDB(t)
	InsertNotification("-100123", "BTCEUR", ">", 45000)
	InsertNotification("456", "ETHEUR", "<", 1500.5)

	if all := GetAllNotifications(); len(all) != 2 {
		t.Fatalf("got %d rows, want 2", len(all))
	}
	// Group chats have negative IDs
	mine := GetUserNotifications("-100123")
	if len(mine) != 1 {
		t.Fatalf("got %d rows for the chat, want 1", len(mine))
	}
	n := mine[0]
	if n.UserId != "-100123" || n.Symbol != "BTCEUR" || n.CompareCondition != ">" || n.CompareValue != 45000 || n.Counter != 3 {
		t.Errorf("unexpected row: %+v", n)
	}
}

func TestDeleteNotificationNeedsEveryFieldToMatch(t *testing.T) {
	useTempDB(t)
	InsertNotification("1", "BTCEUR", ">", 45000)

	misses := []struct {
		user, symbol, condition string
		value                   float64
	}{
		{"2", "BTCEUR", ">", 45000},
		{"1", "ETHEUR", ">", 45000},
		{"1", "BTCEUR", "<", 45000},
		{"1", "BTCEUR", ">", 45001},
	}
	for _, m := range misses {
		if n, err := DeleteNotification(m.user, m.symbol, m.condition, m.value); n != 0 || err != nil {
			t.Errorf("%+v deleted %d rows, err %v", m, n, err)
		}
	}
	if n, err := DeleteNotification("1", "BTCEUR", ">", 45000); n != 1 || err != nil {
		t.Errorf("exact match deleted %d rows, err %v", n, err)
	}
}

func TestUpdateNotificationSavesCounter(t *testing.T) {
	useTempDB(t)
	InsertNotification("1", "BTCEUR", ">", 45000)

	n := GetAllNotifications()[0]
	n.Counter = 2
	if rows, err := UpdateNotification(n); rows != 1 || err != nil {
		t.Fatalf("updated %d rows, err %v", rows, err)
	}
	if got := GetAllNotifications()[0].Counter; got != 2 {
		t.Errorf("counter is %d, want 2", got)
	}
}

func TestStartKeepsExistingData(t *testing.T) {
	useTempDB(t)
	InsertNotification("1", "BTCEUR", ">", 45000)

	// The bot runs these on every start
	Start_db()
	Create_tables()
	if all := GetAllNotifications(); len(all) != 1 {
		t.Errorf("got %d rows after a restart, want 1", len(all))
	}
}
