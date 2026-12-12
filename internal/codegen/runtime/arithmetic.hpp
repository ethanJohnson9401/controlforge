#ifndef CONTROLFORGE_ARITHMETIC_HPP
#define CONTROLFORGE_ARITHMETIC_HPP

#include <stdint.h>
#include <limits.h>
#include <float.h>
#include <math.h>

namespace cf {

enum class Fault : uint8_t {
    None = 0,
    Overflow = 1,
    DivisionByZero = 2,
    InvalidOperation = 3,
    NonFinite = 4
};

template<typename T>
struct Result {
    T value;
    Fault fault;

    bool ok() const {
        return fault == Fault::None;
    }
};

template<typename T>
inline Result<T> success(T value) {
    return Result<T>{value, Fault::None};
}

template<typename T>
inline Result<T> failure(Fault fault) {
    return Result<T>{T(0), fault};
}

// Fixed-width type metadata.
//
// Avoid relying on native int width or the availability
// of the full C++ standard library on AVR targets.

template<typename T>
struct Bounds;

#define CF_SIGNED_BOUNDS(TYPE, MINIMUM, MAXIMUM) \
    template<>                                 \
    struct Bounds<TYPE> {                      \
        static constexpr bool signedType = true; \
        static constexpr int64_t minimum = MINIMUM; \
        static constexpr int64_t maximum = MAXIMUM; \
    };

#define CF_UNSIGNED_BOUNDS(TYPE, MAXIMUM)       \
    template<>                                 \
    struct Bounds<TYPE> {                      \
        static constexpr bool signedType = false; \
        static constexpr uint64_t minimum = 0; \
        static constexpr uint64_t maximum = MAXIMUM; \
    };

CF_SIGNED_BOUNDS(int8_t, INT8_MIN, INT8_MAX)
CF_SIGNED_BOUNDS(int16_t, INT16_MIN, INT16_MAX)
CF_SIGNED_BOUNDS(int32_t, INT32_MIN, INT32_MAX)
CF_SIGNED_BOUNDS(int64_t, INT64_MIN, INT64_MAX)

CF_UNSIGNED_BOUNDS(uint8_t, UINT8_MAX)
CF_UNSIGNED_BOUNDS(uint16_t, UINT16_MAX)
CF_UNSIGNED_BOUNDS(uint32_t, UINT32_MAX)
CF_UNSIGNED_BOUNDS(uint64_t, UINT64_MAX)

#undef CF_SIGNED_BOUNDS
#undef CF_UNSIGNED_BOUNDS

// Select signed or unsigned arithmetic at compile time.

template<typename T, bool Signed>
struct IntegerArithmetic;

// Signed arithmetic implementation.

template<typename T>
struct IntegerArithmetic<T, true> {
    static Result<T> add(T left, T right) {
        const int64_t a = left;
        const int64_t b = right;

        const int64_t low = Bounds<T>::minimum;
        const int64_t high = Bounds<T>::maximum;

        if ((b > 0 && a > high - b) ||
            (b < 0 && a < low - b)) {
            return failure<T>(Fault::Overflow);
        }

        return success<T>(static_cast<T>(a + b));
    }

    static Result<T> sub(T left, T right) {
        const int64_t a = left;
        const int64_t b = right;

        const int64_t low = Bounds<T>::minimum;
        const int64_t high = Bounds<T>::maximum;

        if ((b > 0 && a < low + b) ||
            (b < 0 && a > high + b)) {
            return failure<T>(Fault::Overflow);
        }

        return success<T>(static_cast<T>(a - b));
    }

    static Result<T> mul(T left, T right) {
        const int64_t a = left;
        const int64_t b = right;

        const int64_t low = Bounds<T>::minimum;
        const int64_t high = Bounds<T>::maximum;

        if (a == 0 || b == 0) {
            return success<T>(T(0));
        }

        // Check all four sign combinations before
        // evaluating the potentially overflowing product.

        if (a > 0) {
            if (b > 0) {
                if (a > high / b) {
                    return failure<T>(Fault::Overflow);
                }
            } else {
                if (b < low / a) {
                    return failure<T>(Fault::Overflow);
                }
            }
        } else {
            if (b > 0) {
                if (a < low / b) {
                    return failure<T>(Fault::Overflow);
                }
            } else {
                if (a < high / b) {
                    return failure<T>(Fault::Overflow);
                }
            }
        }

        return success<T>(static_cast<T>(a * b));
    }

    static Result<T> div(T left, T right) {
        const int64_t a = left;
        const int64_t b = right;

        if (b == 0) {
            return failure<T>(Fault::DivisionByZero);
        }

        if (a == Bounds<T>::minimum && b == -1) {
            return failure<T>(Fault::Overflow);
        }

        return success<T>(static_cast<T>(a / b));
    }

    static Result<T> mod(T left, T right) {
        const int64_t a = left;
        const int64_t b = right;

        if (b == 0) {
            return failure<T>(Fault::DivisionByZero);
        }

        // Avoid the undefined C++ INT64_MIN % -1
        // operation while preserving the mathematical
        // remainder of zero.

        if (b == -1) {
            return success<T>(T(0));
        }

        return success<T>(static_cast<T>(a % b));
    }

    static Result<T> neg(T value) {
        const int64_t a = value;

        if (a == Bounds<T>::minimum) {
            return failure<T>(Fault::Overflow);
        }

        return success<T>(static_cast<T>(-a));
    }
};

// Unsigned arithmetic implementation.

template<typename T>
struct IntegerArithmetic<T, false> {
    static Result<T> add(T left, T right) {
        const uint64_t a = left;
        const uint64_t b = right;

        if (a > Bounds<T>::maximum - b) {
            return failure<T>(Fault::Overflow);
        }

        return success<T>(static_cast<T>(a + b));
    }

    static Result<T> sub(T left, T right) {
        const uint64_t a = left;
        const uint64_t b = right;

        if (a < b) {
            return failure<T>(Fault::Overflow);
        }

        return success<T>(static_cast<T>(a - b));
    }

    static Result<T> mul(T left, T right) {
        const uint64_t a = left;
        const uint64_t b = right;

        if (a == 0 || b == 0) {
            return success<T>(T(0));
        }

        if (a > Bounds<T>::maximum / b) {
            return failure<T>(Fault::Overflow);
        }

        return success<T>(static_cast<T>(a * b));
    }

    static Result<T> div(T left, T right) {
        const uint64_t a = left;
        const uint64_t b = right;

        if (b == 0) {
            return failure<T>(Fault::DivisionByZero);
        }

        return success<T>(static_cast<T>(a / b));
    }

    static Result<T> mod(T left, T right) {
        const uint64_t a = left;
        const uint64_t b = right;

        if (b == 0) {
            return failure<T>(Fault::DivisionByZero);
        }

        return success<T>(static_cast<T>(a % b));
    }

    static Result<T> neg(T) {
        return failure<T>(Fault::InvalidOperation);
    }
};

// Public integer arithmetic interface.

template<typename T>
inline Result<T> add(T a, T b) {
    return IntegerArithmetic<T, Bounds<T>::signedType>::add(a, b);
}

template<typename T>
inline Result<T> sub(T a, T b) {
    return IntegerArithmetic<T, Bounds<T>::signedType>::sub(a, b);
}

template<typename T>
inline Result<T> mul(T a, T b) {
    return IntegerArithmetic<T, Bounds<T>::signedType>::mul(a, b);
}

template<typename T>
inline Result<T> div(T a, T b) {
    return IntegerArithmetic<T, Bounds<T>::signedType>::div(a, b);
}

template<typename T>
inline Result<T> mod(T a, T b) {
    return IntegerArithmetic<T, Bounds<T>::signedType>::mod(a, b);
}

template<typename T>
inline Result<T> neg(T value) {
    return IntegerArithmetic<T, Bounds<T>::signedType>::neg(value);
}

// REAL arithmetic.
//
// Verify that float has the binary32 representation
// expected by the Structured Text REAL type.

static_assert(
    sizeof(float) == 4 &&
    FLT_RADIX == 2 &&
    FLT_MANT_DIG == 24 &&
    FLT_MAX_EXP == 128,
    "ControlForge requires binary32 REAL support"
);

inline Result<float> checkedReal(float value) {
    if (!isfinite(value)) {
        return failure<float>(Fault::NonFinite);
    }

    return success<float>(value);
}

template<>
inline Result<float> add<float>(float a, float b) {
    if (!isfinite(a) || !isfinite(b)) {
        return failure<float>(Fault::NonFinite);
    }

    return checkedReal(a + b);
}

template<>
inline Result<float> sub<float>(float a, float b) {
    if (!isfinite(a) || !isfinite(b)) {
        return failure<float>(Fault::NonFinite);
    }

    return checkedReal(a - b);
}

template<>
inline Result<float> mul<float>(float a, float b) {
    if (!isfinite(a) || !isfinite(b)) {
        return failure<float>(Fault::NonFinite);
    }

    return checkedReal(a * b);
}

template<>
inline Result<float> div<float>(float a, float b) {
    if (!isfinite(a) || !isfinite(b)) {
        return failure<float>(Fault::NonFinite);
    }

    if (b == 0.0f) {
        return failure<float>(Fault::DivisionByZero);
    }

    return checkedReal(a / b);
}

template<>
inline Result<float> mod<float>(float, float) {
    return failure<float>(Fault::InvalidOperation);
}

template<>
inline Result<float> neg<float>(float value) {
    return checkedReal(-value);
}

} // namespace cf

#endif // CONTROLFORGE_ARITHMETIC_HPP