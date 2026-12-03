package keeper_test

import (
	"context"
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	keepertest "github.com/productscience/inference/testutil/keeper"
	"github.com/productscience/inference/x/streamvesting/keeper"
	"github.com/productscience/inference/x/streamvesting/types"
)

// TestModuleSolvencyInvariant proves the invariant red→green:
// it stays solvent with no obligations, trips when a vesting schedule is credited
// without the module account being funded, and clears once the module is funded to cover it.
func TestModuleSolvencyInvariant(t *testing.T) {
	// Match the account prefix the rest of the package uses (set in KeeperTestSuite.SetupTest),
	// so this test is correct regardless of execution order within the package.
	sdk.GetConfig().SetBech32PrefixForAccount("gonka", "gonka")

	k, ctx, bankMock, _ := keepertest.StreamVestingKeeperWithBankMocks(t)

	// Drive the module-account balance the invariant observes.
	var held sdk.Coins
	bankMock.EXPECT().
		SpendableCoins(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ sdk.AccAddress) sdk.Coins { return held }).
		AnyTimes()

	inv := keeper.ModuleSolvencyInvariant(k)

	// 1. Baseline: no schedules, empty balance → solvent.
	held = sdk.NewCoins()
	msg, broken := inv(ctx)
	require.False(t, broken, msg)

	// 2. Credit a schedule owing 1000 but DO NOT fund the module account → insolvent (RED).
	participant := sdk.AccAddress([]byte("participant_address_")) // 20 bytes
	require.NoError(t, k.SetVestingSchedule(ctx, types.VestingSchedule{
		ParticipantAddress: participant.String(),
		EpochAmounts: []types.EpochCoins{
			{Coins: sdk.NewCoins(sdk.NewInt64Coin("ngonka", 1000))},
		},
	}))
	msg, broken = inv(ctx)
	require.True(t, broken, "expected the solvency invariant to trip while the module is underfunded: %s", msg)

	// 3. Fund the module account to cover the obligation → solvent again (GREEN control).
	held = sdk.NewCoins(sdk.NewInt64Coin("ngonka", 1000))
	msg, broken = inv(ctx)
	require.False(t, broken, msg)
}
