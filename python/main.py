class Person(object):
    def __init__(self, name, age, adress):
        self.name = name
        self.age = age
        self.adress = adress
    def get_info(self, name, age, adress):
        return name, age, adress
tom = Person("Tom", 18, "house1")
print("Имя:", tom.name, "  Возраст:", tom.age, "  Адрес:", tom.adress)
    