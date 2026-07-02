# Analysis 4: Scaling

Include your answer in this README and submit it by creating an issue with the title `scaling`.

Suppose you have a computer that requires 1 minute to solve problem instances of size n=1000. Suppose your new computer 
runs 1000 times faster. What instance sizes can be run in 1 minute, assuming the following time complexities T(n) for 
the problem? (hint: represent 1000 in the same way as the right hand side of the equation)

**T(n) = n**

T(1000)=1000

1000 = n/1000

n = 1000 × 1000 = **1,000,000**

---
**T(n) = n^3**

T(1000) = 1000^3 = 10^9

10^9 = (n^3)/1000 

n^3 = 10^12

n = 10^4 = **10,000**

---

**T(n) = 10^n**

T(1000) = 10^1000

10^1000 = (10^n)/1000

10n = 10^1003

n = **1003**

---
What is the major implication of the results of the previous question? That is, are faster computers a solution to the 
problem of algorithmic complexity? Explain.

Not necessarily, this showed that time complexity makes a significant impact on how long it take to solve a problem of 
algorithmic complexity.
- The first instance, the problem size increased by a factor of 1000 with the new computer.
- The second instance, the problem size increased by a factor of 10 with the new computer.
- The third instance, the problem size had a small increase with the new computer.

For the instance with the highest time complexity, it can compute more data in the same amount of time, but it is not a
huge difference. Reducing its time complexity would be the best option.
