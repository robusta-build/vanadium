# Ubiquitous language of the domain vanadium

Vanadium follows a Simplified DDD: the few notions of Domain-Driven Design that steer code, kept by Nicolas after ten years of practice, the rest of classic DDD dropped.



## Simplified Domain Driven Design

- Simplified Domain Driven Design
- Domain: a part of the business of project. There is the why of the project, but also what is needed to know and work on. A vibe-coded project starts with 1 to 3 domains, and a complex project of several months and several people ends with 8 or 10.
- Entity: A programming object with an ID saved in the base, a Java object for instance or SQL row. Example: a Customer or an Account
- Aggregate: the unit a domain is talking about: aCustomer is an aggregate of User, Account, Address, etc. Customer is both an Entity and an Aggregate. It belongs to one domain : Sales.
- Satellite — an aggregate used in a domain other than its own: A Customer object in the Shipping domain will have only a few attributes of the Customer in the Sales domain  

What we throw away:

- Root Aggregate  ; Bounded Context ; SubDomains ; core/support/generic