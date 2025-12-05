import functools
import logging
import time
from pathlib import Path
from typing import Any, Callable

logging.basicConfig(level=logging.WARNING)


def timer(func: Callable) -> Callable:
    """Decorator that logs the execution time of a function."""

    @functools.wraps(func)
    def wrapper(*args: Any, **kwargs: Any) -> Any:
        start_time = time.perf_counter()
        result = func(*args, **kwargs)
        end_time = time.perf_counter()
        elapsed = end_time - start_time
        logging.info(f"{func.__name__} took {elapsed:.4f} seconds")
        return result

    return wrapper


def accumulating_timer(func: Callable) -> Callable:
    """Decorator that accumulates total time across all calls."""
    total_time = 0.0
    call_count = 0

    @functools.wraps(func)
    def wrapper(*args: Any, **kwargs: Any) -> Any:
        nonlocal total_time, call_count
        start_time = time.perf_counter()
        result = func(*args, **kwargs)
        end_time = time.perf_counter()

        total_time += end_time - start_time
        call_count += 1

        return result

    def report() -> None:
        """Print accumulated timing statistics."""
        avg_time = total_time / call_count if call_count > 0 else 0
        logging.info(
            f"{func.__name__}: {call_count} calls, {total_time:.4f}s total, {avg_time:.6f}s avg"
        )

    wrapper.report = report  # type: ignore
    wrapper.total_time = lambda: total_time  # type: ignore
    wrapper.call_count = lambda: call_count  # type: ignore

    return wrapper


class santas_safe(object):
    def __init__(self, starting_index: int, num_ints: int) -> None:
        self.current_index: int = starting_index
        self.num_ints: int = num_ints + 1

        logging.debug(f"Starting index is {starting_index}, num of ints is {num_ints}")
        if starting_index > num_ints or starting_index < 0:
            raise ValueError(
                "Starting index must be greater than 0 and less than num_ints"
            )

    @accumulating_timer
    def __add__(self, val: str) -> int:
        val = val.strip()
        self.current_index = (self.current_index + self._numberify(val)) % self.num_ints
        logging.debug(f"The dial is rotated {val} to point at {self.current_index}")
        return self.current_index

    @staticmethod
    @accumulating_timer
    def _numberify(val: str) -> int:
        if val.lower().startswith("r"):
            return int(val[1:])
        elif val.lower().startswith("l"):
            return -int(val[1:])
        else:
            raise ValueError(f'The combo starts with {val[1]}, not "l", or "r".')


@timer
def simple(starting_index: int, num_of_numbers: int, combo_file: Path) -> None:
    safe = santas_safe(starting_index=starting_index, num_ints=num_of_numbers)
    dial_at_zero: int = 0

    with open(combo_file, "r") as f:
        lines = f.readlines()
        for line in lines:
            if (safe + line) == 0:
                dial_at_zero += 1
    print(f"The dial was a zero {dial_at_zero} times")

    safe.__add__.report()  # type: ignore
    santas_safe._numberify.report()  # type: ignore


def main() -> None:
    starting_index: int = 50
    num_of_numbers: int = 99
    combo_file: Path = Path("day1/input.txt")
    simple(
        starting_index=starting_index,
        num_of_numbers=num_of_numbers,
        combo_file=combo_file,
    )


if __name__ == "__main__":
    main()
