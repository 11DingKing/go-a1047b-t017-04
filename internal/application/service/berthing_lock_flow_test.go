package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/arcticfreight/dispatch/internal/domain/berthing"
	"github.com/arcticfreight/dispatch/internal/domain/booking"
)

// lockableSlot persists a pending slot whose escort window is already confirmed
// so it can be locked under rule three.
func lockableSlot(t *testing.T, berth *BerthingService, slotID, voyageID string, maxLines int) {
	t.Helper()
	slot := berthing.NewSlot(slotID, voyageID, "PB-1",
		time.Now().Add(48*time.Hour), time.Now().Add(50*time.Hour), maxLines)
	slot.ConfirmEscort()
	if err := berth.CreateSlot(context.Background(), slot); err != nil {
		t.Fatalf("create slot %s: %v", slotID, err)
	}
}

// mustFinish runs fn and fails the test if it has not returned within d.
func mustFinish(t *testing.T, what string, d time.Duration, fn func() error) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- fn() }()
	select {
	case err := <-done:
		return err
	case <-time.After(d):
		t.Fatalf("%s did not return within %s", what, d)
		return nil
	}
}

// An unknown slot id is a normal client mistake: it must be reported and must
// not affect any later berthing operation.
func TestLockSlotStillWorksAfterUnknownSlotID(t *testing.T) {
	st := newTestStore()
	berth := NewBerthingService(st)
	ctx := context.Background()
	lockableSlot(t, berth, "SLB-1", "VB1", 2)

	if err := berth.LockSlot(ctx, "SLB-MISSING", "B-1"); !errors.Is(err, ErrSlotNotFound) {
		t.Fatalf("expected ErrSlotNotFound for an unknown slot id, got %v", err)
	}

	err := mustFinish(t, "LockSlot on an existing slot", 3*time.Second, func() error {
		return berth.LockSlot(ctx, "SLB-1", "B-1")
	})
	if err != nil {
		t.Fatalf("locking an existing slot after the unknown id failed: %v", err)
	}

	slot, err := berth.GetSlot(ctx, "SLB-1")
	if err != nil {
		t.Fatalf("get slot: %v", err)
	}
	if slot.Status != berthing.SlotLocked {
		t.Fatalf("expected slot to be locked, got %s", slot.Status)
	}
	if slot.OperationLines != 1 {
		t.Fatalf("expected one operation line, got %d", slot.OperationLines)
	}
}

// Two unknown slot ids in a row must behave the same way.
func TestLockSlotReportsUnknownSlotIDRepeatedly(t *testing.T) {
	st := newTestStore()
	berth := NewBerthingService(st)
	ctx := context.Background()

	if err := berth.LockSlot(ctx, "SLB-MISSING-A", "B-1"); !errors.Is(err, ErrSlotNotFound) {
		t.Fatalf("first unknown slot id: expected ErrSlotNotFound, got %v", err)
	}
	err := mustFinish(t, "second LockSlot on an unknown slot id", 3*time.Second, func() error {
		return berth.LockSlot(ctx, "SLB-MISSING-B", "B-2")
	})
	if !errors.Is(err, ErrSlotNotFound) {
		t.Fatalf("second unknown slot id: expected ErrSlotNotFound, got %v", err)
	}
}

// Concurrent line allocation on a real slot must keep working after an unknown
// slot id was used.
func TestAllocateBerthingStillWorksAfterUnknownSlotID(t *testing.T) {
	st := newTestStore()
	alloc := NewAllocationService(st)
	berth := NewBerthingService(st)
	ctx := context.Background()
	lockableSlot(t, berth, "SLB-2", "VB2", 2)

	if err := berth.LockSlot(ctx, "SLB-MISSING-C", "B-9"); !errors.Is(err, ErrSlotNotFound) {
		t.Fatalf("expected ErrSlotNotFound for an unknown slot id, got %v", err)
	}

	base := time.Now()
	candidates := []*booking.Booking{
		booking.NewBooking("FLOW-A", "S1", booking.CargoTypeBattery,
			booking.SensitivityHigh, 1, base.Add(24*time.Hour), "VB2", "PB-1"),
		booking.NewBooking("FLOW-B", "S2", booking.CargoTypeBattery,
			booking.SensitivityLow, 1, base.Add(48*time.Hour), "VB2", "PB-1"),
	}
	for _, c := range candidates {
		mustSubmit(t, alloc, c)
	}

	var results []AllocationResult
	err := mustFinish(t, "AllocateBerthing", 3*time.Second, func() error {
		var aerr error
		results, aerr = berth.AllocateBerthing(ctx, "SLB-2", candidates)
		return aerr
	})
	if err != nil {
		t.Fatalf("allocate berthing after the unknown id failed: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected two allocation results, got %+v", results)
	}
	for _, r := range results {
		if !r.Allocated {
			t.Fatalf("candidate %s should have taken an operation line: %+v", r.BookingNumber, r)
		}
	}
}
