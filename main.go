package main

import (
	"fmt"
	"myapp/helper"
	"time"
    "sync"
)

/*

=====================Best practices====================================
Define variables as "local" as possible

*/

/*

=====================Package level variables============================
Defined at the top outside all functions
They can be accessed inside any of the functions
package-level variables cannot be initialized using := shorthand operator
=========================================================================

*/

var conferenceName string = "Go Conference"

const conferenceTickets = 50

var remainingTickets uint = 50
var bookings = make([]UserData, 0) // Empty list of UserData struct

type UserData struct {
	firstName   string
	lastName    string
	email       string
	userTickets uint
}

var wg = sync.WaitGroup{}  // used for main thread to wait for other goroutines to finish

func main() {

	greetUsers()

	firstName, lastName, email, userTickets := getUserInputs()
	isValidName, isValidEmail, isValidTicketNumber := helper.ValidateUserInputs(firstName, lastName, email, userTickets, remainingTickets)

	if isValidName && isValidEmail && isValidTicketNumber {

		bookTicket(userTickets, firstName, lastName, email)

        wg.Add(1)  // add a goroutine to the wait group
		go sendTicket(userTickets, firstName, lastName, email) // concurrency

		//get first names
		firstNames := getFirstNames()
		fmt.Printf("The first names of bookings are: %v\n", firstNames)

		var noTicketsRemaining bool = remainingTickets == 0 //or noTicketsRemaining := remainingTickets == 0

		if noTicketsRemaining {
			//end the program
			fmt.Println("Our conference is Booked out!")
			// break
		}
	} else {
		if !isValidName {
			fmt.Printf("First name or last name you entered is too short\n")
		}

		if !isValidEmail {
			fmt.Printf("Email address you entered doesn't contain @ sign\n")
		}

		if !isValidTicketNumber {
			fmt.Printf("Number of tickets you entered invalid\n")
		}

		fmt.Printf("Your input is invalid. Please try again.\n")

	}

    wg.Wait()  // wait for all goroutines to finish

}

func greetUsers() {

	fmt.Printf("Welcome to %s Booking application\n", conferenceName)
	fmt.Printf("We have total of %d tickets and %d are still available.\n", conferenceTickets, remainingTickets)
	fmt.Println("Get your tickets here to attend")
}

func getFirstNames() []string {
	firstNames := []string{}
	for _, booking := range bookings {
		firstNames = append(firstNames, booking.firstName)
	}
	return firstNames
}

func getUserInputs() (string, string, string, uint) {
	var firstName string
	var lastName string
	var email string
	var userTickets uint

	// ask user for their name
	fmt.Println("Enter your first name: ")
	fmt.Scan(&firstName)
	fmt.Println("Enter your last Name: ")
	fmt.Scan(&lastName)
	fmt.Println("Enter your email: ")
	fmt.Scan(&email)
	fmt.Println("Enter number of tickets: ")
	fmt.Scan(&userTickets)

	return firstName, lastName, email, userTickets
}

func bookTicket(userTickets uint, firstName string, lastName string, email string) {
	remainingTickets = remainingTickets - userTickets

	var userData = UserData{
		firstName:   firstName,
		lastName:    lastName,
		email:       email,
		userTickets: userTickets,
	}

	bookings = append(bookings, userData)
	fmt.Printf("List of bookings is %v\n", bookings)

	fmt.Printf("Thank you %s %s for booking %d tickets. You will receive a confirmation email at %s\n", firstName, lastName, userTickets, email)
	fmt.Printf("%v tickets are remailning for %v\n", remainingTickets, conferenceName)

}

func sendTicket(userTickets uint, firstName string, lastName string, email string) {
	time.Sleep(10 * time.Second)
	var tickets = fmt.Sprintf("%v tickets for %v %v ", userTickets, firstName, lastName)
	fmt.Println("#################")
	fmt.Printf("Sending ticket:\n %v to email address %v\n", tickets, email)
	fmt.Println("#################")

    wg.Done()  // mark this goroutine as done
}
