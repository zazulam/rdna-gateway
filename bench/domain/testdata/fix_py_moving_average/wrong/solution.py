def moving_average(values, window, out=[]):
    # The original buggy code from the prompt.
    for i in range(len(values) - window):
        out.append(sum(values[i:i + window]) / window)
    return out
