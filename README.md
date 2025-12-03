# Math Skills

This project reads a file that has a list of numbers (one per line) and displays four basic statistics:

- Average (mean)
- Median
- Variance (population variance)
- Standard Deviation

All results are printed as **rounded integers**.

---

# Input format

The program expects a text file where **each line contains a single number**.

Example `data.txt`:

189
113
121
114
145
110

During the audit, the tester script (./bin/math-skills or ./run.sh math-skills) will generate data.txt. Then run my program with: go run . data.txt or ./math-skills data.txt.