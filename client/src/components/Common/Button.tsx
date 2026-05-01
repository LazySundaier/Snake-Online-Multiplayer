import React from 'react'

interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'secondary' | 'danger'
  size?: 'sm' | 'md' | 'lg'
}

export function Button({ 
  children, 
  variant = 'primary', 
  size = 'md', 
  className = '',
  ...props 
}: ButtonProps) {
  const baseClasses = 'font-mono uppercase transition-all duration-300 cursor-pointer'
  
  const variantClasses = {
    primary: 'bg-transparent border border-[#00ff88] text-[#00ff88] hover:bg-[#00ff88] hover:text-[#0a0a0a] hover:shadow-[0_0_10px_#00ff88,0_0_20px_#00ff88]',
    secondary: 'bg-transparent border border-[#666] text-[#666] hover:border-[#999] hover:text-[#999]',
    danger: 'bg-transparent border border-[#ff0044] text-[#ff0044] hover:bg-[#ff0044] hover:text-white',
  }
  
  const sizeClasses = {
    sm: 'px-3 py-1 text-sm',
    md: 'px-5 py-2 text-base',
    lg: 'px-8 py-3 text-lg',
  }
  
  return (
    <button 
      className={`${baseClasses} ${variantClasses[variant]} ${sizeClasses[size]} ${className}`}
      {...props}
    >
      {children}
    </button>
  )
}
