# Method

## Inputs

```
capacity = days * hoursPerDay
demand   = sum(target)
budget   = min(capacity, demand)
```

## Allocation

```
share_i = budget * weight_i / sum(weight of subjects still short)
take_i  = min(share_i, target_i - got_i)
```

Hours freed by a subject that reaches its target are redistributed in the next round. The loop ends
when nothing changes or every target is met.

## Scheduling

```
for each day:
    room = hoursPerDay
    for each subject in deadline order (earliest first, undated last):
        if subject.deadline > 0 and day > subject.deadline: skip
        take = min(room, remaining)
        place take hours, room -= take
```

Chemistry, due on day 2, therefore takes the whole first day. That is the documented rule, and the
tests assert that no subject is ever placed after its deadline.

## Outputs

```
planned   = sum of scheduled hours
idle      = max(0, capacity - planned)
shortfall = sum(target) - planned
```

## Worked example

Physics 10 h (weight 3, due day 5), maths 8 h (weight 2), chemistry 3 h (weight 1, due day 2),
7 days at 3 h.

```
capacity 21, demand 21, budget 21
shares 3:2:1 -> 10.5, 7.0, 3.5 -> capped by targets -> 10, 7, 3, one hour left over
leftover goes to maths -> physics 10, maths 8, chemistry 3
day 1 chemistry 3; days 2-4 physics 3 each; day 5 physics 1 + maths 2; days 6-7 maths 3 each
shortfall 0
```

The tests assert the totals and the deadline rule; the CLI check in CI asserts the same numbers.
