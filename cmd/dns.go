/* Package cmd содержит команды для работы с DNS.
 Предоставляет функционал для DNS lookup, reverse DNS lookup
 и получения информации о доменных именах. */
package cmd

import (
	"fmt"
	stdnet "net"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var dnsCmd = &cobra.Command{
	Use:   "dns",
	Short: "Команды для работы с DNS",
	Long:  "Команды для DNS lookup, reverse DNS и получения информации о доменах",
}

var lookupCmd = &cobra.Command{
	Use:   "lookup [hostname]",
	Short: "Получить IP адреса для доменного имени",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		hostname := args[0]
		dnsLookup(hostname)
	},
}

var reverseCmd = &cobra.Command{
	Use:   "reverse [ip]",
	Short: "Получить доменное имя для IP адреса (reverse DNS)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		ip := args[0]
		reverseDNS(ip)
	},
}

func init() {
	dnsCmd.AddCommand(lookupCmd)
	dnsCmd.AddCommand(reverseCmd)
	
	networkCmd.AddCommand(dnsCmd)
}

/* dnsLookup выполняет DNS lookup для указанного доменного имени.
 Выводит все IP адреса (IPv4 и IPv6), связанные с доменом. */
func dnsLookup(hostname string) {
	color.Cyan("\n╔════════════════════════════════════════════════════════════╗")
	color.Cyan("║                    DNS LOOKUP                            ║")
	color.Cyan("╚════════════════════════════════════════════════════════════╝\n")
	
	color.Yellow("Доменное имя: %s\n", hostname)
	
	ips, err := stdnet.LookupIP(hostname)
	if err != nil {
		color.Red("Ошибка DNS lookup: %v", err)
		return
	}
	
	if len(ips) == 0 {
		color.Yellow("IP адреса не найдены")
		return
	}
	
	color.Green("Найдено IP адресов: %d\n", len(ips))
	fmt.Println(string(color.CyanString("────────────────────────────────────────────────────────────────────────")))
	
	ipv4Count := 0
	ipv6Count := 0
	
	for _, ip := range ips {
		if ip.To4() != nil {
			color.Green("  IPv4: %s\n", ip.String())
			ipv4Count++
		} else {
			color.Cyan("  IPv6: %s\n", ip.String())
			ipv6Count++
		}
	}
	
	fmt.Println()
	fmt.Printf("IPv4: %d, IPv6: %d\n", ipv4Count, ipv6Count)
	
	txtRecords, _ := stdnet.LookupTXT(hostname)
	if len(txtRecords) > 0 {
		fmt.Println()
		color.Yellow("TXT записи:")
		for _, txt := range txtRecords {
			fmt.Printf("  %s\n", txt)
		}
	}
	
	mxRecords, _ := stdnet.LookupMX(hostname)
	if len(mxRecords) > 0 {
		fmt.Println()
		color.Yellow("MX записи (почтовые серверы):")
		for _, mx := range mxRecords {
			fmt.Printf("  %s (приоритет: %d)\n", mx.Host, mx.Pref)
		}
	}
}

/* reverseDNS выполняет reverse DNS lookup для указанного IP адреса.
Выводит доменное имя, связанное с IP адресом. */
func reverseDNS(ip string) {
	color.Cyan("\n╔════════════════════════════════════════════════════════════╗")
	color.Cyan("║                  REVERSE DNS LOOKUP                      ║")
	color.Cyan("╚════════════════════════════════════════════════════════════╝\n")
	
	parsedIP := stdnet.ParseIP(ip)
	if parsedIP == nil {
		color.Red("Ошибка: неверный формат IP адреса")
		return
	}
	
	color.Yellow("IP адрес: %s\n", ip)
	
	hostnames, err := stdnet.LookupAddr(ip)
	if err != nil {
		color.Red("Ошибка reverse DNS lookup: %v", err)
		return
	}
	
	if len(hostnames) == 0 {
		color.Yellow("Доменное имя не найдено")
		return
	}
	
	color.Green("Найдено доменных имен: %d\n", len(hostnames))
	fmt.Println(string(color.CyanString("────────────────────────────────────────────────────────────────────────")))
	
	for _, hostname := range hostnames {
		color.Green("  %s\n", hostname)
	}
}

