package main

import "fmt"

// версия до йоты и ооп
type Character struct {
	hpCurrent   int32
	hpMax       int32
	manaCurrent int32
	manaMax     int32

	equipment [4]EquipmentItem
	inventory []Item
}

type EquipmentItem struct {
	placement string
	name      string
	weight    int32
}
type ItemType int

const (
	HealthPotion ItemType = iota
	ManaPotion
)

type Item struct {
	itemType ItemType
	name     string
	effect   string
	quantity int32
}

var character = Character{
	hpCurrent:   50,
	hpMax:       100,
	manaCurrent: 30,
	manaMax:     100,
	equipment: [4]EquipmentItem{
		{
			placement: "head",
			name:      "Iron Helmet",
			weight:    5,
		},
		{
			placement: "weapon",
			name:      "Thunderfury, Blessed Blade of the Windseeker",
			weight:    7,
		},
		{
			placement: "body",
			name:      "Leather Armor",
			weight:    2,
		},
		{
			placement: "legs",
			name:      "Leather Shoes",
			weight:    1,
		},
	},

	inventory: []Item{
		{
			itemType: HealthPotion,
			name:     "Health Potion",
			effect:   "hp",
			quantity: 1,
		},
		{
			itemType: ManaPotion,
			name:     "Mana Potion",
			effect:   "mana",
			quantity: 2,
		},
	},
}

// int 32 в значении текущего здоровья и уровня маны и другой тип эффекта от зелья используются намерено
// чтобы применить преобразование типов наглядно - для себя, и показать, что это уже более или менее освоено
const potionEffectNumber int64 = 50

func main() {
	commands := map[string]func(){
		"инвентарь":  showInventory,
		"снаряжение": showEquipment,
		"персонаж":   showCharacter,

		"лечиться": func() {
			addHpCharacter()
		},

		"мана": func() {
			addManaCharacter()
		},

		"фуллмана": fullMana,
		"фуллхп":   fullHp,
		"помощь":   showHelp,
	}

	var command string

	for {
		fmt.Print("> ")
		fmt.Scan(&command)

		if command == "exit" {
			return
		}

		action, exists := commands[command]

		if exists {
			action()
		} else {
			fmt.Println("Неизвестная команда. Введите \"помощь\".")
		}
	}
}
func showHelp() {
	fmt.Println("Доступные команды:")
	fmt.Println("инвентарь  - показать инвентарь")
	fmt.Println("снаряжение - показать снаряжение")
	fmt.Println("лечиться   - использовать Health Potion")
	fmt.Println("мана       - использовать Mana Potion")
	fmt.Println("персонаж   - показать состояние персонажа")
	fmt.Println("помощь     - показать эту справку")
	fmt.Println("фуллмана     - восстановить полное маны, нужно, если несколько банок маны")
	fmt.Println("фуллхп     - восстановить полное здоровье, нужно, если несколько банок hp")
	fmt.Println("exit       - выйти из программы")
}
func showCharacter() {
	fmt.Println(character)
}
func showEquipment() {
	fmt.Println(character.equipment)
}
func showInventory() {
	fmt.Println(character.inventory)
}
func addHpCharacter() bool {

	if character.hpCurrent >= character.hpMax {
		fmt.Println("HP уже полное")
		return false
	}

	if !checkItem(HealthPotion) {
		fmt.Println("У вас не осталось зелий здоровья!")
		return false
	}

	removeItem("Health Potion")

	character.hpCurrent = min(character.hpCurrent+int32(potionEffectNumber), character.hpMax)

	fmt.Println("Сейчас hp ", character.hpCurrent)

	return character.hpCurrent < character.hpMax
}

func addManaCharacter() bool {
	if character.manaCurrent >= character.manaMax {
		fmt.Println("Мана уже полная")
		return false
	}

	if !checkItem(ManaPotion) {
		fmt.Println("У вас не осталось зелий маны!")
		return false
	}

	removeItem("Mana Potion")

	character.manaCurrent = min(character.manaCurrent+int32(potionEffectNumber), character.manaMax)

	fmt.Println("Сейчас мана ", character.manaCurrent)

	return character.manaCurrent < character.manaMax
}

// Хочу отметить, что эта функция по логике вещей может звучать в длинном и коротком варианте, более характерном для GO.
// Второй вариант находится ниже длинного и закомментирован
func removeItem(name string) {
	for i := 0; i < len(character.inventory); i++ {
		if character.inventory[i].name == name {
			if character.inventory[i].quantity > 1 {
				character.inventory[i].quantity = character.inventory[i].quantity - 1
			} else {
				if i != len(character.inventory)-1 {
					for j := i; j < len(character.inventory)-1; j++ {
						character.inventory[j] = character.inventory[j+1]
					}
				}
				character.inventory = character.inventory[:len(character.inventory)-1]
			}
			return
		}
	}
	fmt.Println(character.inventory)
}
func checkItem(itemType ItemType) bool {
	for _, item := range character.inventory {
		if item.itemType == itemType {
			return true
		}
	}
	return false
}
func fullMana() {
	if addManaCharacter() {
		fullMana()
	}
}
func fullHp() {
	if addHpCharacter() {
		fullHp()
	}
}
