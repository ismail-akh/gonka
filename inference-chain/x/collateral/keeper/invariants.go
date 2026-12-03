package keeper

import (
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"

	"github.com/productscience/inference/x/collateral/types"
)

// RegisterInvariants registers the collateral module invariants with the crisis
// invariant registry.
func RegisterInvariants(ir sdk.InvariantRegistry, k Keeper) {
	ir.RegisterRoute(types.ModuleName, "module-solvency", ModuleSolvencyInvariant(k))
}

// ModuleSolvencyInvariant asserts that the collateral module account holds at least the
// total collateral the module's own records claim it custodies:
//
//	held   = spendable balance of the collateral module account
//	owed   = Σ active CollateralMap amounts + Σ unbonding-collateral amounts
//	broken ⇔ held does NOT cover owed  (the module is insolvent against its own ledger)
//
// This catches a ledger<->balance desync: collateral recorded without coins actually
// escrowed to the module, a slash/withdraw that moves coins out without clearing the
// record (or vice-versa), or an unbonding entry left after its coins were released.
func ModuleSolvencyInvariant(k Keeper) sdk.Invariant {
	return func(ctx sdk.Context) (string, bool) {
		owed := sdk.NewCoins()

		if err := k.IterateCollaterals(ctx, func(_ sdk.AccAddress, amount sdk.Coin) bool {
			owed = owed.Add(amount)
			return false
		}); err != nil {
			return sdk.FormatInvariant(types.ModuleName, "module-solvency",
				fmt.Sprintf("failed to iterate collateral: %v", err)), true
		}

		unbondings, err := k.GetAllUnbondings(ctx)
		if err != nil {
			return sdk.FormatInvariant(types.ModuleName, "module-solvency",
				fmt.Sprintf("failed to read unbonding collateral: %v", err)), true
		}
		for _, u := range unbondings {
			owed = owed.Add(u.Amount)
		}

		moduleAddr := authtypes.NewModuleAddress(types.ModuleName)
		held := k.bankViewKeeper.SpendableCoins(ctx, moduleAddr)

		broken := !held.IsAllGTE(owed)
		return sdk.FormatInvariant(types.ModuleName, "module-solvency",
			fmt.Sprintf("owed (active+unbonding collateral) = %s; held (module balance) = %s; solvent = %t",
				owed, held, !broken)), broken
	}
}
