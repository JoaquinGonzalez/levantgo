	.text
	.globl print
	.type print, @function
print:
	pushq %rdi
	call strlen
	popq %rsi
	movq rt_ttyf, %rdi
	movq %rax, %rdx
	movq $1, %rax # write
	syscall
	ret

	.globl strlen
	.type strlen, @function
strlen:
	xorq %rax, %rax
.1:
	cmpb $0, (%rdi)
	je .2
	addq $1, %rdi
	addq $1, %rax
	jmp .1
.2:
	ret

	.globl _start
	.type _start, @function
_start:
	call rt_init
	call main
	call rt_clean
	call rt_exit
	ret
rt_init:
	leaq rt_ttyfn, %rdi
	movq $2, %rsi
	mov $5, %rdx
	mov $2, %rax # open
	syscall
	cmp $0, %rax
	jl rt_exit
	movq %rax, rt_ttyf
	ret
rt_clean:
	movq rt_ttyf, %rdi
	movq $3, %rax # close
	syscall
	ret
rt_exit:
	mov %rax, %rdi
	movq $60, %rax # exit
	syscall
	ret
	
	.data
rt_ttyf:	.quad 0
rt_ttyfn:	.string "/dev/tty"
