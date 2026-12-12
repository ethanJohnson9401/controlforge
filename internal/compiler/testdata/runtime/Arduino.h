#ifndef CONTROLFORGE_MOCK_ARDUINO_H
#define CONTROLFORGE_MOCK_ARDUINO_H

#include <stdint.h>
#include <assert.h>

#define LOW 0
#define HIGH 1

#define INPUT 0
#define OUTPUT 1
#define INPUT_PULLUP 2

namespace mock {

constexpr int PinCount = 64;

struct Pin {
    int mode;
    int inputLevel;
    int outputLevel;

    unsigned int reads;
    unsigned int writes;
};

static Pin pins[PinCount] = {};

inline void validatePin(int pin) {
    assert(pin >= 0 && pin < PinCount);
}

inline void setInput(int pin, int level) {
    validatePin(pin);

    assert(level == LOW || level == HIGH);

    pins[pin].inputLevel = level;
}

inline int getOutput(int pin) {
    validatePin(pin);

    return pins[pin].outputLevel;
}

inline unsigned int readCount(int pin) {
    validatePin(pin);

    return pins[pin].reads;
}

inline unsigned int writeCount(int pin) {
    validatePin(pin);

    return pins[pin].writes;
}

inline int getMode(int pin) {
    validatePin(pin);

    return pins[pin].mode;
}

} // namespace mock

inline void pinMode(int pin, int mode) {
    mock::validatePin(pin);

    assert(
        mode == INPUT ||
        mode == OUTPUT ||
        mode == INPUT_PULLUP
    );

    mock::pins[pin].mode = mode;
}

inline int digitalRead(int pin) {
    mock::validatePin(pin);

    ++mock::pins[pin].reads;

    return mock::pins[pin].inputLevel;
}

inline void digitalWrite(int pin, int level) {
    mock::validatePin(pin);

    assert(level == LOW || level == HIGH);

    ++mock::pins[pin].writes;

    mock::pins[pin].outputLevel = level;
}

#endif