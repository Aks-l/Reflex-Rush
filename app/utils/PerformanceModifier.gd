class_name PerformanceModifier
extends RefCounted

## Computes f(x) = 2 - e^(ln(1.35) * ((x/0.7))^(2.17)), where x in [0,1]
static func compute(x: float) -> float:
    var cx: float = clampf(x, 0.0, 1.0)
    var inner: float = pow(cx / 0.7, 2.17)
    return 2.0 - exp(log(1.35) * inner)
