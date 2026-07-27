sshm() {
    local cmd=ssh
    [[ $1 == -f ]] && { cmd=sftp; shift; }

    local host=$(awk '/Host [^*]/ {print $2}' ~/.ssh/config | fzy)

    if [[ -n $host ]]; then
        local password=$(security find-generic-password -s "sshm" -a "$host" -w 2>/dev/null)

        if [[ $? -ne 0 || -z $password ]]; then
            echo "Password for $host not found."
            read -s "password?Enter password: "
            echo ""

            if [[ -n $password ]]; then
                security add-generic-password -U -s "sshm" -a "$host" -w "$password"
            else
                return 1
            fi
        fi

        sshpass -d3 $cmd "$host" 3< <(echo -n "$password")
    fi
}
