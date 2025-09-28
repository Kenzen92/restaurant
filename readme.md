This is an application to simulate a working restaurant
The restaurant will have a menu, where items require inventory to make, cost money 
to order and take a certain amount of time to prepare

There will be chefs, waiters and customers

Customers come in and are assigned to a table if there is one free, else they wait
Customers will choose items from the menu to place an order
Customers will consume food for some time and ask for their bill
Once customers have their bill they will pay and leave

Chefs will wait for orders to arrive to the kitchen
Once an order has been placed they will prepare it, consuming stock in the process
Once food is prepared they will deliver it to the gantry (waiting area)

Waiters have 3 jobs:
- Taking orders from customers
- Delivering food from the gantry to the tables
- Giving customers the bill once they finish & taking the payment

The idea is to practice concurrency with threaded applications and task queuing programming techniques
I will utilize shared memory and go routines, using mutex locks for safety and try to avoid race conditions

There will be a main thread that creates a pool of worker threads to represent the various entities required. So one pool of threads to represent customers, one for chefs and one for waiters.
The main thread will initialize the restaurant by setting up the menu, the tables, the inventory and the gantry

The simulation will end when there are no items left on the menu. If there are no race conditions, even though the customers order food at random, the final amount of money made should remain consistent since total meals sold will be the same.

For a simplistic first version there will be one hard coded waiter, one hard coded chef, one hard coded waiter and one table and only one menu item to choose from.