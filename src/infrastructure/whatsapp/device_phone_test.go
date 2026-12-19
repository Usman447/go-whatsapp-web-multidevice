package whatsapp

import (
	"context"
	"errors"
	"testing"

	domainChatStorage "github.com/aldinokemal/go-whatsapp-web-multidevice/domains/chatstorage"
	"github.com/stretchr/testify/require"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
)

func TestDevicePhoneNumberFromIdentity(t *testing.T) {
	inst := NewDeviceInstance("sales", nil, nil)
	for _, tc := range []struct {
		jid  types.JID
		want string
	}{
		{types.NewADJID("6280000000001", types.WhatsAppDomain, 7), "6280000000001"},
		{types.NewJID("123456789", types.HiddenUserServer), ""},
		{types.NewJID("123456789", types.GroupServer), ""},
		{types.NewJID("invalid", types.DefaultUserServer), ""},
	} {
		inst.SetClient(&whatsmeow.Client{Store: &store.Device{ID: &tc.jid}})
		require.Equal(t, tc.want, inst.PhoneNumber(), "JID %s", tc.jid)
	}
}

func TestDevicePhoneNumberAfterFailedLogoutSave(t *testing.T) {
	useFastLogoutHooks(t)
	ctx := t.Context()
	container := newTestSQLStore(t)
	ad := types.NewADJID("6280000000002", types.WhatsAppDomain, 7)
	require.NoError(t, newTestStoreDevice(container, ad, "sales").Save(ctx))
	registry := &keepSlotStubStorage{deviceRecords: []*domainChatStorage.DeviceRecord{
		{DeviceID: "sales", JID: ad.ToNonAD().String(), ADJID: ad.String()},
	}}
	load := func() (*DeviceManager, *DeviceInstance) {
		manager := NewDeviceManager(container, nil, registry)
		require.NoError(t, manager.LoadExistingDevices(ctx))
		slot, ok := manager.GetDevice("sales")
		require.True(t, ok)
		return manager, slot
	}
	manager, slot := load()
	require.Equal(t, ad.User, slot.PhoneNumber())
	savedBefore := len(registry.savedRecords)
	registry.saveErr = errors.New("disk full")
	err := manager.LogoutDeviceKeepSlot(ctx, "sales")
	require.Error(t, err)
	require.NotErrorIs(t, err, registry.saveErr)
	devices, listErr := container.GetAllDevices(ctx)
	require.NoError(t, listErr)
	found := false
	for _, dev := range devices {
		if dev != nil && dev.ID != nil && dev.ID.ToNonAD().String() == ad.ToNonAD().String() {
			found = true
		}
	}
	require.True(t, found, "failed unlink must keep the stored session for a later retry")
	require.Equal(t, ad.User, slot.PhoneNumber())
	require.Equal(t, savedBefore, len(registry.savedRecords))
}

func TestDevicePhoneNumberLogoutRetry(t *testing.T) {
	useFastLogoutHooks(t)
	ctx := t.Context()
	container := newTestSQLStore(t)
	ad := types.NewADJID("6280000000003", types.WhatsAppDomain, 9)
	require.NoError(t, newTestStoreDevice(container, ad, "sales").Save(ctx))
	manager := NewDeviceManager(container, nil, nil)
	require.NoError(t, manager.LoadExistingDevices(ctx))
	slot, ok := manager.GetDevice(ad.ToNonAD().String())
	require.True(t, ok)

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	require.Error(t, manager.LogoutDeviceKeepSlot(cancelled, slot.ID()))
	require.Equal(t, ad.String(), slot.ADJID())
	require.Equal(t, ad.User, slot.PhoneNumber())
	devices, listErr := container.GetAllDevices(ctx)
	require.NoError(t, listErr)
	found := false
	for _, dev := range devices {
		if dev != nil && dev.ID != nil && dev.ID.ToNonAD().String() == ad.ToNonAD().String() {
			found = true
		}
	}
	require.True(t, found, "a cancelled unlink must leave the stored session in place")

	require.Error(t, manager.LogoutDeviceKeepSlot(ctx, slot.ID()))
	require.Equal(t, ad.User, slot.PhoneNumber())
}
