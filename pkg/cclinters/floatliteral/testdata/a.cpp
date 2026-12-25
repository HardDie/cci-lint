auto ok = {1.0_km, 1.0s, 1.s, 1'000.0f, 1.0f128, 1.0bf16, 0x1'0p1f, 1'000, 0x1'0};

auto bad = {
	1'000.0,   // want "'1'000.0' has no suffix, so it is a double, write '1'000.0f'"
	1'000.,    // want "'1'000.' is a double and has no digit after the point, write '1'000.0f'"
	1'0e1'0,   // want "'1'0e1'0' has no suffix, so it is a double, write '1'0e1'0f'"
	1._km,     // want "'1._km' has no digit after the point, write '1.0_km'"
	.5bf16,    // want "'.5bf16' has no digit before the point, write '0.5bf16'"
};

auto raw = R"(1.0)";
