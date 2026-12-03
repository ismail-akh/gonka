package keeper_test

import (
	"context"
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	keepertest "github.com/productscience/inference/testutil/keeper"
	"github.com/productscience/inference/x/collateral/keeper"
)

// TestModuleSolvencyInvariant proves the collateral solvency invariant red→green:
// solvent with no records, trips when collateral is recorded without the module being
// funded, and clears once the module account covers it.
func TestModuleSolvencyInvariant(t *testing.T) {
	// Match the account prefix the rest of the package uses, regardless of test order.
	sdk.GetConfig().SetBech32PrefixForAccount("gonka", "gonka")

	k, ctx, bankMock, _ := keepertest.CollateralKeeperWithBankMocks(t)

	var held sdk.Coins
	bankMock.EXPECT().
		SpendableCoins(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ sdk.AccAddress) sdk.Coins { return held }).
		AnyTimes()

	inv := keeper.ModuleSolvencyInvariant(k)

	// 1. Baseline: no collateral recorded, empty balance → solvent.
	held = sdk.NewCoins()
	msg, broken := inv(ctx)
	require.False(t, broken, msg)

	// 2. Record 1000 collateral but DO NOT fund the module account → insolvent (RED).
	participant := sdk.AccAddress([]byte("participant_address_")) // 20 bytes
	require.NoError(t, k.SetCollateral(ctx, participant, sdk.NewInt64Coin("ngonka", 1000)))
	msg, broken = inv(ctx)
	require.True(t, broken, "expected the solvency invariant to trip while the module is underfunded: %s", msg)

	// 3. Fund the module account to cover it → solvent again (GREEN control).
	held = sdk.NewCoins(sdk.NewInt64Coin("ngonka", 1000))
	msg, broken = inv(ctx)
	require.False(t, broken, msg)
}
