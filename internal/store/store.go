package store

import (
	"sync"

	"github.com/google/uuid"
)

type Event struct {
	Kind string
}

type Item struct {
	ID       string
	Name     string
	Price    int
	Quantity int
	Claims   map[string]int
}

func (it *Item) ClaimedTotal() int {
	n := 0
	for _, v := range it.Claims {
		n += v
	}
	return n
}

func (it *Item) Available() int {
	return it.Quantity - it.ClaimedTotal()
}

func (it *Item) OverClaimed() bool {
	return it.ClaimedTotal() > it.Quantity
}

type Payment struct {
	TotalCents int
	TipCents   int
}

type Lobby struct {
	ID       string
	HostID   string
	Image    []byte
	Items    []*Item
	Members  map[string]string
	Payments map[string]Payment
	Open     bool

	mu   sync.Mutex
	subs map[chan Event]struct{}
}

type Store struct {
	mu      sync.RWMutex
	lobbies map[string]*Lobby
}

func New() *Store {
	return &Store{lobbies: map[string]*Lobby{}}
}

func (s *Store) CreateLobby(hostID string, img []byte, items []*Item) *Lobby {
	l := &Lobby{
		ID:       uuid.NewString(),
		HostID:   hostID,
		Image:    img,
		Items:    items,
		Members:  map[string]string{},
		Payments: map[string]Payment{},
		subs:     map[chan Event]struct{}{},
	}
	s.mu.Lock()
	s.lobbies[l.ID] = l
	s.mu.Unlock()
	return l
}

func (s *Store) Get(id string) (*Lobby, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	l, ok := s.lobbies[id]
	return l, ok
}

func (l *Lobby) Subscribe() chan Event {
	ch := make(chan Event, 8)
	l.mu.Lock()
	l.subs[ch] = struct{}{}
	l.mu.Unlock()
	return ch
}

func (l *Lobby) Unsubscribe(ch chan Event) {
	l.mu.Lock()
	delete(l.subs, ch)
	l.mu.Unlock()
	close(ch)
}

func (l *Lobby) Broadcast(e Event) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for ch := range l.subs {
		select {
		case ch <- e:
		default:
		}
	}
}

func (l *Lobby) WithLock(fn func()) {
	l.mu.Lock()
	defer l.mu.Unlock()
	fn()
}

func (l *Lobby) AddItem(name string, price, quantity int) *Item {
	if quantity < 1 {
		quantity = 1
	}
	it := &Item{
		ID:       uuid.NewString(),
		Name:     name,
		Price:    price,
		Quantity: quantity,
		Claims:   map[string]int{},
	}
	l.mu.Lock()
	l.Items = append(l.Items, it)
	l.mu.Unlock()
	return it
}

func (l *Lobby) UpdateItem(itemID, name string, price, quantity int) bool {
	if quantity < 1 {
		quantity = 1
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, it := range l.Items {
		if it.ID == itemID {
			it.Name = name
			it.Price = price
			it.Quantity = quantity
			return true
		}
	}
	return false
}

func (l *Lobby) SplitItem(itemID string, quantity int) bool {
	if quantity < 2 {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, it := range l.Items {
		if it.ID == itemID {
			it.Price = (it.Price + quantity/2) / quantity
			it.Quantity = quantity
			return true
		}
	}
	return false
}

func (l *Lobby) DeleteItem(itemID string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i, it := range l.Items {
		if it.ID == itemID {
			l.Items = append(l.Items[:i], l.Items[i+1:]...)
			return true
		}
	}
	return false
}

func (l *Lobby) AdjustClaim(itemID, userID string, delta int) bool {
	if delta == 0 {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, it := range l.Items {
		if it.ID != itemID {
			continue
		}
		current := it.Claims[userID]
		next := current + delta
		if next < 0 {
			next = 0
		}
		if next == current {
			return false
		}
		if next == 0 {
			delete(it.Claims, userID)
		} else {
			it.Claims[userID] = next
		}
		return true
	}
	return false
}

func (l *Lobby) SetMember(userID, nickname string) {
	l.mu.Lock()
	l.Members[userID] = nickname
	l.mu.Unlock()
}

func (l *Lobby) SnapshotItems() []*Item {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]*Item, len(l.Items))
	for i, it := range l.Items {
		claims := make(map[string]int, len(it.Claims))
		for k, v := range it.Claims {
			claims[k] = v
		}
		out[i] = &Item{
			ID:       it.ID,
			Name:     it.Name,
			Price:    it.Price,
			Quantity: it.Quantity,
			Claims:   claims,
		}
	}
	return out
}

func (l *Lobby) SetPayment(userID string, total, tip int) {
	l.mu.Lock()
	l.Payments[userID] = Payment{TotalCents: total, TipCents: tip}
	l.mu.Unlock()
}

func (l *Lobby) Unpay(userID string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.Payments[userID]; !ok {
		return false
	}
	delete(l.Payments, userID)
	return true
}

func (l *Lobby) SnapshotPayments() map[string]Payment {
	l.mu.Lock()
	defer l.mu.Unlock()
	m := make(map[string]Payment, len(l.Payments))
	for k, v := range l.Payments {
		m[k] = v
	}
	return m
}

func (l *Lobby) SnapshotMembers() map[string]string {
	l.mu.Lock()
	defer l.mu.Unlock()
	m := make(map[string]string, len(l.Members))
	for k, v := range l.Members {
		m[k] = v
	}
	return m
}
