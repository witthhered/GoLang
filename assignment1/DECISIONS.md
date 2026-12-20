1. Library keeps books in a map, and BankAccount keeps transactions in a slice. Why does each collection fit its job? What would get worse if you swapped them?

Map and slice are different. Map does not display order of what element was after another, slice does. Map is more useful to keep a lot variables, and all of elements has its own ID, unlike slice. Transactions will lose its track of when did moneyu come from and where is spent, well have to make every transaction unique in some way, like adding ID which is unnecessary. Library, i mean we could make it real
2. Name one of your methods that must have a pointer receiver. What exactly goes wrong with a value receiver, and how did you check it?

in bank we have Deposit() and Withdraw() that NEEDS to take a link for exact element/ bank account in our case. Those func makes it easy to change the bank account values, as its own. If we take value instead of pointer, we would change only a local copy of that bank account, in other words nothing will change outside the method. But IG we can make it by inserting a modified value back in the bankaccount
3. Company keeps two kinds of employees in one map. How does ListEmployees print the right details for each kind without knowing the concrete type?

we have a method for a interface, GetDetails(), its different based on with which type of struct are you working with, if you call it with fulltimeemployee type, it has only 3 values, if parttimeemployee, we have 4. It works only cause we have both structs under one interface, and marked inside GetDetails()
  
4. Change request (describe, do not implement): the library must list available books in the order they were added. What do you change in your types and methods, and why?

i think its more reliable to make ids automatic, its more logically right, and we dont have to change much. To list them by order, easy, we just keep iterating with Ids
5. Checkpoint: what did your reviewer find, and what did you change after it (or why did you change nothing)?

two decimals thing. In shapes.go i had a problem where it prints only int like values if you dont have any numbers after the dot. So i added the, bu using printf formating
