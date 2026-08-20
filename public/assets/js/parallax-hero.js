/**
 * Componente ParallaxHero - Design System iau2
 * Gerencia a animação baseada em scroll e a sequência de frames de fundo.
 */
class ParallaxHero {
    constructor(element, props = {}) {
        this.container = element;
        this.props = {
            images: props.images || [],
            introText: props.introText || 'Olá, bem-vindo(a) ao',
            title: props.title || '{[ Made In ACI HUB ]}',
            subtitle: props.subtitle || 'Uma experiência visual cinematográfica com movimento, profundidade e presença marcante para páginas de alto impacto.',
            logoUrl: props.logoUrl || undefined,
            accentColor: props.accentColor || undefined,
            ...props
        };
        
        this.init();
    }

    init() {
        // Monta a estrutura interna se não existir
        this.container.classList.add('parallax-hero-container');
        
        // Customização de cor de destaque
        if (this.props.accentColor) {
            this.container.style.setProperty('--primary-color', this.props.accentColor);
        }

        // Criando a camada de stage de frames
        const stage = document.createElement('div');
        stage.className = 'parallax-hero-stage';
        
        this.props.images.forEach((imgUrl, index) => {
            const frame = document.createElement('div');
            frame.className = `parallax-hero-frame ${index === 0 ? 'active' : ''}`;
            frame.style.backgroundImage = `url('${imgUrl}')`;
            stage.appendChild(frame);
        });
        
        // Camada de iluminação
        const ambient = document.createElement('div');
        ambient.className = 'parallax-hero-ambient';
        stage.appendChild(ambient);
        
        this.container.appendChild(stage);

        // Bloco de conteúdo
        const content = document.createElement('article');
        content.className = 'parallax-hero-content';
        
        // Logo opcional
        if (this.props.logoUrl) {
            const logo = document.createElement('img');
            logo.className = 'parallax-hero-logo';
            logo.src = this.props.logoUrl;
            logo.alt = 'Logo';
            content.appendChild(logo);
        }

        // Texto introdutório
        const intro = document.createElement('span');
        intro.className = 'parallax-hero-intro';
        intro.textContent = this.props.introText;
        content.appendChild(intro);

        // Título principal
        const title = document.createElement('h1');
        title.className = 'parallax-hero-title';
        title.textContent = this.props.title.replace('\\n', '\n');
        content.appendChild(title);

        // Subtítulo
        const subtitle = document.createElement('p');
        subtitle.className = 'parallax-hero-subtitle';
        subtitle.textContent = this.props.subtitle;
        content.appendChild(subtitle);

        // Barra de progresso do scroll
        const progressContainer = document.createElement('div');
        progressContainer.className = 'parallax-hero-progress';
        
        const progressBar = document.createElement('span');
        progressBar.className = 'parallax-hero-progress-bar';
        progressContainer.appendChild(progressBar);
        content.appendChild(progressContainer);

        this.container.appendChild(content);

        // Registrando lógica de animação por rolagem
        this.setupScrollTrigger();
    }

    setupScrollTrigger() {
        const frames = this.container.querySelectorAll('.parallax-hero-frame');
        const progressBar = this.container.querySelector('.parallax-hero-progress-bar');
        
        if (frames.length === 0) return;

        // Se GSAP e ScrollTrigger estiverem disponíveis, usamos ScrollTrigger profissional
        if (window.gsap && window.ScrollTrigger) {
            window.gsap.registerPlugin(window.ScrollTrigger);
            
            // Garantir valores iniciais limpos
            window.gsap.set(frames, { opacity: 0, scale: 1.08 });
            window.gsap.set(frames[0], { opacity: 1, scale: 1.01 });
            
            // Criando a timeline vinculada ao scroll
            const tl = window.gsap.timeline({
                scrollTrigger: {
                    trigger: this.container,
                    start: 'top top',
                    end: '+=200%',
                    scrub: true,
                    pin: true,
                    anticipatePin: 1,
                    onUpdate: (self) => {
                        if (progressBar) {
                            progressBar.style.width = `${Math.round(self.progress * 100)}%`;
                        }
                    }
                }
            });

            frames.forEach((frame, index) => {
                if (index === 0) return;
                tl.to(frame, { opacity: 1, scale: 1.01, duration: 1.2 }, index * 1.0)
                  .to(frames[index - 1], { opacity: 0, scale: 1.1, duration: 1.2 }, index * 1.0);
            });
            
        } else {
            // Fallback elegante com IntersectionObserver e scroll padrão se GSAP não estiver carregado
            let ticking = false;
            
            const handleScroll = () => {
                if (!ticking) {
                    window.requestAnimationFrame(() => {
                        const rect = this.container.getBoundingClientRect();
                        const scrollPercent = Math.max(0, Math.min(1, -rect.top / (rect.height - window.innerHeight)));
                        
                        if (progressBar) {
                            progressBar.style.width = `${scrollPercent * 100}%`;
                        }

                        // Determinar qual frame exibir
                        const totalFrames = frames.length;
                        const activeIndex = Math.min(totalFrames - 1, Math.floor(scrollPercent * totalFrames));
                        
                        frames.forEach((frame, idx) => {
                            if (idx === activeIndex) {
                                frame.classList.add('active');
                            } else {
                                frame.classList.remove('active');
                            }
                        });

                        ticking = false;
                    });
                    ticking = true;
                }
            };

            window.addEventListener('scroll', handleScroll);
        }
    }
}

// Expõe globalmente
window.ParallaxHero = ParallaxHero;
