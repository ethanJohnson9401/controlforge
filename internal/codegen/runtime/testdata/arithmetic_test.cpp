#include "../arithmetic.hpp"

#include <cassert>
#include <cmath>
#include <iostream>
#include <limits>
#include <random>

using cf::Fault;
using cf::Result;

template<typename T>
void expectValue(Result<T> result, T expected) {
    assert(result.ok());
    assert(result.fault == Fault::None);
    assert(result.value == expected);
}

template<typename T>
void expectFault(Result<T> result, Fault expected) {
    assert(!result.ok());
    assert(result.fault == expected);
    assert(result.value == T(0));
}

// Exhaustive tests for every pair of 8-bit operands.
//
// int64_t safely represents every mathematical result
// of an operation on two 8-bit integers.

template<typename T>
void verifyEightBitResult(
    Result<T> result,
    int64_t expected
) {
    const int64_t low =
        std::numeric_limits<T>::min();

    const int64_t high =
        std::numeric_limits<T>::max();

    if (expected < low || expected > high) {
        expectFault(result, Fault::Overflow);
    } else {
        expectValue(
            result,
            static_cast<T>(expected)
        );
    }
}

template<typename T>
void exhaustiveEightBit() {
    const int low =
        std::numeric_limits<T>::min();

    const int high =
        std::numeric_limits<T>::max();

    uint64_t operations = 0;

    for (int a = low; a <= high; ++a) {
        for (int b = low; b <= high; ++b) {
            const T left = static_cast<T>(a);
            const T right = static_cast<T>(b);

            verifyEightBitResult(
                cf::add<T>(left, right),
                int64_t(a) + int64_t(b)
            );

            verifyEightBitResult(
                cf::sub<T>(left, right),
                int64_t(a) - int64_t(b)
            );

            verifyEightBitResult(
                cf::mul<T>(left, right),
                int64_t(a) * int64_t(b)
            );

            if (b == 0) {
                expectFault(
                    cf::div<T>(left, right),
                    Fault::DivisionByZero
                );

                expectFault(
                    cf::mod<T>(left, right),
                    Fault::DivisionByZero
                );
            } else {
                verifyEightBitResult(
                    cf::div<T>(left, right),
                    int64_t(a) / int64_t(b)
                );

                verifyEightBitResult(
                    cf::mod<T>(left, right),
                    int64_t(a) % int64_t(b)
                );
            }

            operations += 5;
        }
    }

    std::cout
        << "8-bit exhaustive operations: "
        << operations
        << '\n';
}

template<typename T>
void signedBoundaries() {
    const T low =
        std::numeric_limits<T>::min();

    const T high =
        std::numeric_limits<T>::max();

    expectValue(
        cf::add<T>(T(100), T(20)),
        T(120)
    );

    expectFault(
        cf::add<T>(high, T(1)),
        Fault::Overflow
    );

    expectFault(
        cf::add<T>(low, T(-1)),
        Fault::Overflow
    );

    expectValue(
        cf::add<T>(high, T(-1)),
        static_cast<T>(high - 1)
    );

    expectFault(
        cf::sub<T>(low, T(1)),
        Fault::Overflow
    );

    expectFault(
        cf::sub<T>(high, T(-1)),
        Fault::Overflow
    );

    expectValue(
        cf::sub<T>(low, low),
        T(0)
    );

    expectValue(
        cf::mul<T>(T(-5), T(-4)),
        T(20)
    );

    expectValue(
        cf::mul<T>(T(-5), T(4)),
        T(-20)
    );

    expectValue(
        cf::mul<T>(T(5), T(-4)),
        T(-20)
    );

    expectValue(
        cf::mul<T>(T(5), T(4)),
        T(20)
    );

    expectValue(
        cf::mul<T>(low, T(0)),
        T(0)
    );

    expectValue(
        cf::mul<T>(low, T(1)),
        low
    );

    expectFault(
        cf::mul<T>(low, T(-1)),
        Fault::Overflow
    );

    expectFault(
        cf::mul<T>(T(-1), low),
        Fault::Overflow
    );

    expectFault(
        cf::mul<T>(high, T(2)),
        Fault::Overflow
    );

    expectFault(
        cf::mul<T>(low, T(2)),
        Fault::Overflow
    );

    expectFault(
        cf::mul<T>(T(2), low),
        Fault::Overflow
    );

    expectFault(
        cf::mul<T>(low, low),
        Fault::Overflow
    );

    expectValue(
        cf::div<T>(T(-7), T(3)),
        T(-2)
    );

    expectValue(
        cf::div<T>(T(7), T(-3)),
        T(-2)
    );

    expectFault(
        cf::div<T>(low, T(-1)),
        Fault::Overflow
    );

    expectFault(
        cf::div<T>(T(10), T(0)),
        Fault::DivisionByZero
    );

    expectValue(
        cf::mod<T>(T(-7), T(3)),
        T(-1)
    );

    expectValue(
        cf::mod<T>(T(7), T(-3)),
        T(1)
    );

    expectValue(
        cf::mod<T>(low, T(-1)),
        T(0)
    );

    expectFault(
        cf::mod<T>(T(10), T(0)),
        Fault::DivisionByZero
    );

    expectValue(
        cf::neg<T>(T(10)),
        T(-10)
    );

    expectValue(
        cf::neg<T>(T(-10)),
        T(10)
    );

    expectFault(
        cf::neg<T>(low),
        Fault::Overflow
    );
}

template<typename T>
void unsignedBoundaries() {
    const T high =
        std::numeric_limits<T>::max();

    expectValue(
        cf::add<T>(T(100), T(20)),
        T(120)
    );

    expectValue(
        cf::add<T>(high, T(0)),
        high
    );

    expectFault(
        cf::add<T>(high, T(1)),
        Fault::Overflow
    );

    expectValue(
        cf::sub<T>(high, high),
        T(0)
    );

    expectFault(
        cf::sub<T>(T(0), T(1)),
        Fault::Overflow
    );

    expectValue(
        cf::mul<T>(high, T(1)),
        high
    );

    expectValue(
        cf::mul<T>(high, T(0)),
        T(0)
    );

    expectFault(
        cf::mul<T>(high, T(2)),
        Fault::Overflow
    );

    expectFault(
        cf::mul<T>(high, high),
        Fault::Overflow
    );

    expectValue(
        cf::div<T>(T(100), T(3)),
        T(33)
    );

    expectFault(
        cf::div<T>(high, T(0)),
        Fault::DivisionByZero
    );

    expectValue(
        cf::mod<T>(T(17), T(5)),
        T(2)
    );

    expectFault(
        cf::mod<T>(high, T(0)),
        Fault::DivisionByZero
    );

    expectFault(
        cf::neg<T>(T(1)),
        Fault::InvalidOperation
    );

    expectFault(
        cf::neg<T>(T(0)),
        Fault::InvalidOperation
    );
}

void realArithmetic() {
    expectValue(
        cf::add<float>(1.5f, 2.5f),
        4.0f
    );

    expectValue(
        cf::sub<float>(5.0f, 2.5f),
        2.5f
    );

    expectValue(
        cf::mul<float>(2.5f, 4.0f),
        10.0f
    );

    expectValue(
        cf::div<float>(23.75f, 2.0f),
        11.875f
    );

    expectValue(
        cf::neg<float>(23.75f),
        -23.75f
    );

    expectFault(
        cf::div<float>(10.0f, 0.0f),
        Fault::DivisionByZero
    );

    expectFault(
        cf::div<float>(10.0f, -0.0f),
        Fault::DivisionByZero
    );

    expectFault(
        cf::mod<float>(10.0f, 3.0f),
        Fault::InvalidOperation
    );

    const float high =
        std::numeric_limits<float>::max();

    expectFault(
        cf::mul<float>(high, 2.0f),
        Fault::NonFinite
    );

    expectFault(
        cf::add<float>(high, high),
        Fault::NonFinite
    );

    expectFault(
        cf::sub<float>(-high, high),
        Fault::NonFinite
    );

    const float infinity =
        std::numeric_limits<float>::infinity();

    const float nan =
        std::numeric_limits<float>::quiet_NaN();

    expectFault(
        cf::add<float>(infinity, 1.0f),
        Fault::NonFinite
    );

    expectFault(
        cf::mul<float>(nan, 1.0f),
        Fault::NonFinite
    );

    expectFault(
        cf::neg<float>(infinity),
        Fault::NonFinite
    );

    expectFault(
        cf::div<float>(1.0f, nan),
        Fault::NonFinite
    );

    const auto negativeZero =
        cf::neg<float>(0.0f);

    assert(negativeZero.ok());
    assert(std::signbit(negativeZero.value));
}

// Test wider integer arithmetic using an independent
// native 128-bit reference implementation.
//
// This is test-only code. The Arduino runtime does not
// require 128-bit integer support.

template<typename T>
void verifyWide(
    Result<T> result,
    __int128 expected
) {
    const __int128 low =
        std::numeric_limits<T>::min();

    const __int128 high =
        std::numeric_limits<T>::max();

    if (expected < low || expected > high) {
        expectFault(result, Fault::Overflow);
    } else {
        expectValue(
            result,
            static_cast<T>(expected)
        );
    }
}

template<typename T>
void randomizedSigned(uint64_t seed) {
    std::mt19937_64 random(seed);

    std::uniform_int_distribution<int64_t> distribution(
        std::numeric_limits<T>::min(),
        std::numeric_limits<T>::max()
    );

    for (int i = 0; i < 10000; ++i) {
        const T a = static_cast<T>(
            distribution(random)
        );

        const T b = static_cast<T>(
            distribution(random)
        );

        const __int128 left = a;
        const __int128 right = b;

        verifyWide(
            cf::add<T>(a, b),
            left + right
        );

        verifyWide(
            cf::sub<T>(a, b),
            left - right
        );

        verifyWide(
            cf::mul<T>(a, b),
            left * right
        );

        if (b == 0) {
            expectFault(
                cf::div<T>(a, b),
                Fault::DivisionByZero
            );

            expectFault(
                cf::mod<T>(a, b),
                Fault::DivisionByZero
            );
        } else {
            verifyWide(
                cf::div<T>(a, b),
                left / right
            );

            verifyWide(
                cf::mod<T>(a, b),
                left % right
            );
        }

        verifyWide(
            cf::neg<T>(a),
            -left
        );
    }
}

template<typename T>
void randomizedUnsigned(uint64_t seed) {
    std::mt19937_64 random(seed);

    std::uniform_int_distribution<uint64_t> distribution(
        0,
        std::numeric_limits<T>::max()
    );

    const unsigned __int128 high =
        std::numeric_limits<T>::max();

    for (int i = 0; i < 10000; ++i) {
        const T a = static_cast<T>(
            distribution(random)
        );

        const T b = static_cast<T>(
            distribution(random)
        );

        const unsigned __int128 left = a;
        const unsigned __int128 right = b;

        const auto sum = left + right;

        if (sum > high) {
            expectFault(
                cf::add<T>(a, b),
                Fault::Overflow
            );
        } else {
            expectValue(
                cf::add<T>(a, b),
                static_cast<T>(sum)
            );
        }

        const auto product = left * right;

        if (product > high) {
            expectFault(
                cf::mul<T>(a, b),
                Fault::Overflow
            );
        } else {
            expectValue(
                cf::mul<T>(a, b),
                static_cast<T>(product)
            );
        }

        if (a < b) {
            expectFault(
                cf::sub<T>(a, b),
                Fault::Overflow
            );
        } else {
            expectValue(
                cf::sub<T>(a, b),
                static_cast<T>(left - right)
            );
        }

        if (b == 0) {
            expectFault(
                cf::div<T>(a, b),
                Fault::DivisionByZero
            );

            expectFault(
                cf::mod<T>(a, b),
                Fault::DivisionByZero
            );
        } else {
            expectValue(
                cf::div<T>(a, b),
                static_cast<T>(left / right)
            );

            expectValue(
                cf::mod<T>(a, b),
                static_cast<T>(left % right)
            );
        }
    }
}

int main() {
    exhaustiveEightBit<int8_t>();
    exhaustiveEightBit<uint8_t>();

    signedBoundaries<int8_t>();
    signedBoundaries<int16_t>();
    signedBoundaries<int32_t>();
    signedBoundaries<int64_t>();

    unsignedBoundaries<uint8_t>();
    unsignedBoundaries<uint16_t>();
    unsignedBoundaries<uint32_t>();
    unsignedBoundaries<uint64_t>();

    std::cout
        << "Integer boundary tests passed\n";

    randomizedSigned<int16_t>(4256);
    randomizedSigned<int32_t>(4256);
    randomizedSigned<int64_t>(4256);

    randomizedUnsigned<uint16_t>(4256);
    randomizedUnsigned<uint32_t>(4256);
    randomizedUnsigned<uint64_t>(4256);

    std::cout
        << "Randomized integer tests passed\n";

    realArithmetic();

    std::cout
        << "REAL arithmetic tests passed\n";

    std::cout
        << "All arithmetic runtime tests passed\n";

    return 0;
}