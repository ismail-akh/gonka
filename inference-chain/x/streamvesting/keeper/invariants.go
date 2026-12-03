package keeper

import (
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"

	"github.com/productscience/inference/x/streamvesting/types"
)

// RegisterInvariants registers the streamvesting module invariants with the crisis
// invariant registry. A deviation trips the registered route (halting the chain when
// run under the crisis module, or failing the simulation / invariant check).
func RegisterInvariants(ir sdk.InvariantRegistry, k Keeper) {
	ir.RegisterRoute(types.ModuleName, "module-solvency", ModuleSolvencyInvariant(k))
}

// ModuleSolvencyInvariant asserts that the streamvesting module account holds at least
// the total unreleased vesting that the module's own records claim it owes:
//
//	held   = spendable balance of the streamvesting module account
//	owed   = Σ over every VestingSchedule of Σ EpochAmounts[].Coins  (all unreleased amounts)
//	broken ⇔ held does NOT cover owed  (the module is insolvent against its own ledger)
//
// This catches the schedule↔balance desync class: a schedule credited without the backing
// coins being escrowed, an arithmetic overflow that writes a schedule while the transfer
// is skipped, or a schedule removed without releasing/burning its coins. ">=" (solvency)
// is used rather than "==" so a legitimate surplus is not reported; an exact-accounting
// variant that also flags over-funding can be added as a second route.
func ModuleSolvencyInvariant(k Keeper) sdk.Invariant {
	return func(ctx sdk.Context) (string, bool) {
		schedules, err := k.GetAllVestingSchedules(ctx)
		if err != nil {
			return sdk.FormatInvariant(types.ModuleName, "module-solvency",
				fmt.Sprintf("failed to read vesting schedules: %v", err)), true
		}

		owed := sdk.NewCoins()
		for _, s := range schedules {
			for _, ec := range s.EpochAmounts {
				owed = owed.Add(ec.Coins...)
			}
		}

		moduleAddr := authtypes.NewModuleAddress(types.ModuleName)
		held := k.bankKeeper.SpendableCoins(ctx, moduleAddr)

		broken := !held.IsAllGTE(owed)
		return sdk.FormatInvariant(types.ModuleName, "module-solvency",
			fmt.Sprintf("owed (unreleased vesting) = %s; held (module balance) = %s; solvent = %t",
				owed, held, !broken)), broken
	}
}
