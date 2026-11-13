package realtime

import "testing"

func TestHubDeliversOnlyToThatUser(t *testing.T) {
	h := newHub()
	tab1, unsub1 := h.subscribe(1)
	tab2, unsub2 := h.subscribe(1)
	other, unsubOther := h.subscribe(2)
	defer unsub1()
	defer unsub2()
	defer unsubOther()

	h.deliver(Event{UserID: 1, Type: "chat.message"})

	for name, ch := range map[string]<-chan Event{"tab1": tab1, "tab2": tab2} {
		select {
		case ev := <-ch:
			if ev.Type != "chat.message" {
				t.Errorf("%s got type %q", name, ev.Type)
			}
		default:
			t.Errorf("%s got nothing", name)
		}
	}
	select {
	case ev := <-other:
		t.Errorf("user 2 got %+v", ev)
	default:
	}
}

func TestHubUnsubscribeTwiceIsSafe(t *testing.T) {
	h := newHub()
	ch, unsub := h.subscribe(1)
	unsub()
	unsub()
	if _, ok := <-ch; ok {
		t.Fatal("channel still open after unsubscribe")
	}
	if len(h.subs) != 0 {
		t.Fatalf("subs not cleaned up: %v", h.subs)
	}
}

func TestHubDropsOnlyTheSlowConnection(t *testing.T) {
	h := newHub()
	slow, unsubSlow := h.subscribe(1)
	fast, unsubFast := h.subscribe(1)
	defer unsubFast()

	for i := 0; i <= subscriberBuffer; i++ {
		h.deliver(Event{UserID: 1, Type: "chat.message"})
		<-fast // the fast tab keeps up
	}

	n := 0
	for range slow {
		n++
	}
	if n != subscriberBuffer {
		t.Fatalf("slow tab got %d buffered events before close, want %d", n, subscriberBuffer)
	}
	unsubSlow() // already removed by deliver; must not double-close

	h.deliver(Event{UserID: 1, Type: "chat.message"})
	if _, ok := <-fast; !ok {
		t.Fatal("fast tab was closed too")
	}
}
