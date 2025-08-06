package server

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
	"time"
)

// linuxLogo - приветственное сообщение с логотипом
var linuxLogo = "Welcome to TCP-Chat!\n" +
	"         _nnnn_\n" +
	"        dGGGGMMb\n" +
	"       @p~qp~~qMb\n" +
	"       M|@||@) M|\n" +
	"       @,----.JM|\n" +
	"      JS^\\__/  qKL\n" +
	"     dZP        qKRb\n" +
	"    dZP          qKKb\n" +
	"   fZP            SMMb\n" +
	"   HZM            MMMM\n" +
	"   FqM            MMMM\n" +
	" __| \".        |\\dS\"qML\n" +
	" |    `.       | `' \\Zq\n" +
	"_)      \\.___.,|     .'\n" +
	"\\____   )MMMMMP|   .'\n" +
	"     `-'       `--'\n" +
	"[ENTER YOUR NAME]: "

// Client - структура клиента
type Client struct {
	conn net.Conn
	name string
}

// handleConnection - обработка нового подключения
func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	_, err := conn.Write([]byte(linuxLogo)) // Отправка приветствия
	if err != nil {
		log.Printf("Error sending welcome message: %v", err)
		return
	}

	reader := bufio.NewReader(conn)
	name, err := reader.ReadString('\n') // Чтение имени
	if err != nil {
		log.Printf("Error reading name: %v", err)
		return
	}
	name = strings.TrimSpace(name)
	if name == "" {
		conn.Write([]byte("Name cannot be empty\n")) // Проверка пустого имени
		return
	}

	client := &Client{conn: conn, name: name}
	s.mutex.Lock()
	if s.isNameTaken(name, client) { // Проверка уникальности имени
		conn.Write([]byte("This name is already taken. Please choose another one.\n"))
		s.mutex.Unlock()
		return
	}
	s.mutex.Unlock()

	s.clientChan <- client // Добавление клиента в канал

	_, err = conn.Write([]byte("You are now connected to the chat!\n Use /nick <newname> to change name.\n"))
	if err != nil {
		log.Printf("Error sending connection confirmation: %v", err)
		return
	}

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() { // Чтение сообщений
		message := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(message, "/listuser") {
			// !!!
			// newMessage := fmt.Sprint("List of users in chat:\n")
			extraText := strings.TrimSpace(strings.TrimPrefix(message, "/listuser"))
			s.mutex.Lock()

			if extraText != "" {
				conn.Write([]byte("There is no argument after /whoami command!\n"))
				s.mutex.Unlock()
				continue
			}

			timestamp := time.Now().Format("2006-01-02 15:04:05")
			formattedMsg := fmt.Sprintf("[%s]:%s", timestamp, "List of users in chat:\n")

			var totalUsers string

			for user := range s.clients {
				if user.name == client.name {
					totalUsers += "[" + timestamp + "]:" + user.name + " <- [You]" + "\n"
					continue
				}
				totalUsers += "[" + timestamp + "]:" + user.name + "\n"
			}

			conn.Write([]byte(formattedMsg + totalUsers))
			s.mutex.Unlock()
		} else if strings.HasPrefix(message, "/whoami") {
			viewName := client.name
			extraText := strings.TrimSpace(strings.TrimPrefix(message, "/whoami"))

			s.mutex.Lock()
			if extraText != "" {
				conn.Write([]byte("There is no argument after /whoami command!\n"))
				s.mutex.Unlock()
				continue
			}

			newMessage := fmt.Sprintf("Your name: %s\n", viewName)
			timestamp := time.Now().Format("2006-01-02 15:04:05")
			formattedMsg := fmt.Sprintf("[%s]:%s", timestamp, newMessage)
			conn.Write([]byte(formattedMsg))
			s.mutex.Unlock()

		} else if strings.HasPrefix(message, "/nick") {
			newName := strings.TrimSpace(strings.TrimPrefix(message, "/nick"))
			oldName := client.name

			s.mutex.Lock()
			if newName == "" {
				conn.Write([]byte("Error: name mustn't be empty!\n"))
				s.mutex.Unlock()
				continue
			}
			if s.isNameTaken(newName, client) {
				conn.Write([]byte("Error: name already exists!\n"))
				s.mutex.Unlock()
				continue
			}
			s.mutex.Unlock()

			client.name = newName
			newMessage := fmt.Sprintf("%s changed name to %s", oldName, newName)
			timestamp := time.Now().Format("2006-01-02 15:04:05")
			formattedMsg := fmt.Sprintf("[%s][%s]:%s", timestamp, oldName, newMessage)
			log.Printf("Received from %s: %s", client.name, message) // This should be removed or remained?
			s.broadcast <- formattedMsg

			// s.clientChan <- client // This must be here for situation
		} else if message != "" {

			timestamp := time.Now().Format("2006-01-02 15:04:05")
			formattedMsg := fmt.Sprintf("[%s][%s]:%s", timestamp, client.name, message)
			log.Printf("Received from %s: %s", client.name, message)
			s.broadcast <- formattedMsg // Отправка публичного сообщения

		}
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Error reading from %s: %v", client.name, err)
	}
	s.quitChan <- client // Удаление клиента
}

// isNameTaken - проверка, занято ли имя
func (s *Server) isNameTaken(name string, currentClient *Client) bool {
	for client := range s.clients {
		if (client != currentClient && strings.EqualFold(client.name, name)) || client.name == name {
			return true
		}
	}
	return false
}
