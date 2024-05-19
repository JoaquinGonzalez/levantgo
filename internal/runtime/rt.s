	.text
	.globl print
print:
	push %ebp
	mov %esp, %ebp
	mov rt_ttyf, %ebx
	mov 8(%ebp), %ecx
	push %ecx
	call strlen
	add $4, %esp
	mov %eax, %edx
	mov 8(%ebp), %ecx
	mov $4, %eax
	int $0x80
	pop %ebp
	ret

	.text
	.globl strlen
strlen:
	push %ebp
	mov %esp, %ebp
	mov 8(%ebp), %edi
	mov $0, %eax
strlen_loop:
	cmpb $0, (%edi)
	je strlen_quit
	inc %edi
	inc %eax
	jmp strlen_loop
strlen_quit:
	pop %ebp
	ret

	.text
	.globl mod
mod: // mod(int, int) -> int
	push %ebp
	mov %esp, %ebp
	mov 8(%ebp), %ebx
	mov 12(%ebp), %eax
	mov $0, %edx
	idiv %ebx
	mov %edx, %eax
	mov %ebp, %esp
	pop %ebp
	ret

	.text
	.globl _start
_start:
	call rt_init
	call main
	call rt_clean
	call rt_exit
	ret

rt_init:
	call rt_tty_init
	ret
rt_tty_init:
	lea rt_ttyfn, %ebx
	mov $2, %ecx
	mov $5, %eax
	int $0x80
	cmp $0, %eax
	jl rt_exit
	ret
rt_clean:
	mov rt_ttyf, %ebx
	mov $6, %eax
	int $0x80
	ret
rt_exit:
	mov $1, %eax
	int $0x80
	ret

	.data
rt_ttyf:	.long 0
rt_ttyfn:	.string "/dev/tty"
