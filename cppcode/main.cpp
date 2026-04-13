#include <iostream>

class Person {
    public:
    std::string name;
    unsigned age;
    void print() {
        std::cout << "Name: " << name << "\t Age: " << age << std::endl; 
    }
};

int main() {
    Person person;

    person.name = "Alex";
    person.age = 18;
    person.print();
}