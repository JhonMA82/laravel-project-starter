import { useStarter } from './context';

export type Locale = 'en' | 'es' | 'es-MX';

type Dictionary = Record<string, string>;

const spanish: Dictionary = {
    Dashboard: 'Panel',
    Organizations: 'Organizaciones',
    Platform: 'Plataforma',
    Users: 'Usuarios',
    Roles: 'Roles',
    Customers: 'Clientes',
    Documents: 'Documentos',
    'Audit log': 'Registro de auditoría',
    Enterprise: 'Empresa',
    'API tokens': 'Tokens de API',
    Notifications: 'Notificaciones',
    Account: 'Cuenta',
    Appearance: 'Apariencia',
    Components: 'Componentes',
    'Studio gallery': 'Galería Studio',
    Search: 'Buscar',
    'Search pages': 'Buscar páginas',
    'Find a page you can access': 'Encuentra una página a la que tengas acceso',
    'Search pages…': 'Buscar páginas…',
    'No available page matches.': 'Ninguna página disponible coincide.',
    Navigation: 'Navegación',
    'Switch organization': 'Cambiar organización',
    Organization: 'Organización',
    'Account menu': 'Menú de cuenta',
    Settings: 'Ajustes',
    'Sign out': 'Cerrar sesión',
    'Skip to content': 'Saltar al contenido',
    'Toggle theme': 'Cambiar tema',
    'Appearance settings': 'Ajustes de apariencia',
    'Color mode': 'Modo de color',
    Sidebar: 'Barra lateral',
    Collapse: 'Contraer',
    'Content width': 'Ancho del contenido',
    Header: 'Encabezado',
    Typeface: 'Tipografía',
    Density: 'Densidad',
    Theme: 'Tema',
    System: 'Sistema',
    Light: 'Claro',
    Dark: 'Oscuro',
    'Sign in': 'Iniciar sesión',
    'Enter your account details to continue.': 'Introduce los datos de tu cuenta para continuar.',
    'Create your account': 'Crea tu cuenta',
    'Use an email address you can access.': 'Usa una dirección de correo a la que puedas acceder.',
    'Reset your password': 'Restablece tu contraseña',
    'We’ll send a password reset link to your email address.':
        'Enviaremos un enlace para restablecer la contraseña a tu correo.',
    'Send reset link': 'Enviar enlace',
    'Choose a new password': 'Elige una contraseña nueva',
    'Enter and confirm your new password.': 'Introduce y confirma tu contraseña nueva.',
    'Reset password': 'Restablecer contraseña',
    'Reset link expired': 'El enlace de restablecimiento caducó',
    'Request a new link': 'Solicitar un enlace nuevo',
    'Verify your email': 'Verifica tu correo',
    'Open the verification link sent to your address.': 'Abre el enlace de verificación enviado a tu dirección.',
    'Resend verification email': 'Reenviar correo de verificación',
    Name: 'Nombre',
    Email: 'Correo electrónico',
    Password: 'Contraseña',
    'Confirm password': 'Confirmar contraseña',
    'Remember me': 'Recordarme',
    'Forgot your password?': '¿Olvidaste tu contraseña?',
    'Forgot password?': '¿Olvidaste tu contraseña?',
    system: 'Sistema',
    light: 'Claro',
    dark: 'Oscuro',
    sidebar: 'Barra lateral',
    inset: 'Integrada',
    floating: 'Flotante',
    icon: 'Icono',
    offcanvas: 'Fuera de lienzo',
    centered: 'Centrado',
    'full-width': 'Ancho completo',
    sticky: 'Fijo',
    scroll: 'Desplazamiento',
    comfortable: 'Cómoda',
    compact: 'Compacta',
    'Create an account': 'Crear una cuenta',
    'Already registered?': '¿Ya tienes cuenta?',
    Continue: 'Continuar',
    'Back to sign in': 'Volver a iniciar sesión',
    'Account options': 'Opciones de cuenta',
    'Create account': 'Crear cuenta',
    Save: 'Guardar',
    'Saving…': 'Guardando…',
    Cancel: 'Cancelar',
    Confirm: 'Confirmar',
    'Confirm this action to continue.': 'Confirma esta acción para continuar.',
    'No results': 'Sin resultados',
    Selection: 'Selección',
    'Page {page} of {count}': 'Página {page} de {count}',
    Previous: 'Anterior',
    Next: 'Siguiente',
    Columns: 'Columnas',
    '{count} selected': '{count} seleccionados',
    Export: 'Exportar',
    Any: 'Cualquiera',
    From: 'Desde',
    To: 'Hasta',
    'Choose file': 'Elegir archivo',
    'Choose files': 'Elegir archivos',
    'Correct the highlighted fields': 'Corrige los campos señalados',
    'Leave without saving changes?': '¿Salir sin guardar los cambios?',
    'No activity yet': 'Aún no hay actividad',
    'Loading page': 'Cargando página',
    Loading: 'Cargando',
    'No metrics available': 'No hay métricas disponibles',
    'Metrics appear when you have access to a reporting module.':
        'Las métricas aparecen cuando tienes acceso a un módulo de informes.',
    'Recent activity': 'Actividad reciente',
    'Display and region': 'Pantalla y región',
    Locale: 'Idioma',
    'IANA time zone': 'Zona horaria IANA',
    English: 'Inglés',
    'Español (México)': 'Español (México)',
    'Invite users, manage account status and assign roles.':
        'Invita usuarios, gestiona el estado de las cuentas y asigna roles.',
    'Manage action permissions and assign roles.': 'Gestiona permisos de acción y asigna roles.',
    'Invite user': 'Invitar usuario',
    'Edit user': 'Editar usuario',
    'Save user': 'Guardar usuario',
    'Send invitation': 'Enviar invitación',
    'Active account': 'Cuenta activa',
    'Search users': 'Buscar usuarios',
    Status: 'Estado',
    Inactive: 'Inactivo',
    Sort: 'Ordenar',
    'Newest first': 'Más recientes',
    'No users match your filters': 'Ningún usuario coincide con los filtros',
    Actions: 'Acciones',
    Edit: 'Editar',
    'Assign roles': 'Asignar roles',
    'Assign roles to {name}': 'Asignar roles a {name}',
    Activity: 'Actividad',
    'Create role': 'Crear rol',
    'Edit role': 'Editar rol',
    'Save role': 'Guardar rol',
    'Save roles': 'Guardar roles',
    'Role name': 'Nombre del rol',
    Permissions: 'Permisos',
    Role: 'Rol',
    'No roles yet': 'Aún no hay roles',
    Protected: 'Protegido',
    Delete: 'Eliminar',
    'Delete role?': '¿Eliminar rol?',
    'Assignments for this role will be removed.': 'Se eliminarán las asignaciones de este rol.',
    'Member assignments': 'Asignaciones de miembros',
    Member: 'Miembro',
    'Organization roles': 'Roles de la organización',
    'All platform permissions': 'Todos los permisos de la plataforma',
    'Your organizations': 'Tus organizaciones',
    'Choose a workspace to access its records and settings.':
        'Elige un espacio de trabajo para acceder a sus registros y ajustes.',
    'You have no memberships yet.': 'Aún no tienes membresías.',
    'Create an organization': 'Crear una organización',
    'Organization name': 'Nombre de la organización',
    'Create organization': 'Crear organización',
    'Verify your email before creating an organization.': 'Verifica tu correo antes de crear una organización.',
    Suspended: 'Suspendida',
    Active: 'Activa',
    'Switch to {name}': 'Cambiar a {name}',
    'Audit events': 'Eventos de auditoría',
    'Active customers': 'Clientes activos',
    'No notifications': 'Sin notificaciones',
    'Unread notifications': 'Notificaciones sin leer',
    '{count} unread': '{count} sin leer',
};

const messages: Record<Exclude<Locale, 'es-MX'>, Dictionary> = {
    en: {},
    es: spanish,
};

export function normalizeLocale(locale?: string): Locale {
    if (locale === 'es' || locale === 'es-MX') return locale;
    return 'en';
}

function interpolate(template: string, values?: Record<string, string | number>): string {
    if (!values) return template;
    return template.replace(/\{(\w+)\}/g, (match, key: string) =>
        Object.prototype.hasOwnProperty.call(values, key) ? String(values[key]) : match,
    );
}

export function translate(locale: string | undefined, key: string, values?: Record<string, string | number>): string {
    const normalized = normalizeLocale(locale);
    const dictionary = messages[normalized === 'es-MX' ? 'es' : normalized];
    return interpolate(dictionary[key] ?? key, values);
}

export function useI18n() {
    const { appearance } = useStarter();
    const locale = normalizeLocale(appearance?.locale);
    const timezone = appearance?.timezone || 'UTC';
    const t = (key: string, values?: Record<string, string | number>) => translate(locale, key, values);
    const formatDate = (value: string | number | Date, options?: Intl.DateTimeFormatOptions) => {
        const date = value instanceof Date ? value : new Date(value);
        if (Number.isNaN(date.getTime())) return String(value);
        try {
            return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeZone: timezone, ...options }).format(
                date,
            );
        } catch {
            return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', ...options }).format(date);
        }
    };
    const formatNumber = (value: number, options?: Intl.NumberFormatOptions) => {
        try {
            return new Intl.NumberFormat(locale, options).format(value);
        } catch {
            return String(value);
        }
    };
    const formatCurrency = (value: number, currency = 'USD') =>
        new Intl.NumberFormat(locale, { style: 'currency', currency }).format(value);
    return { locale, timezone, t, formatDate, formatNumber, formatCurrency };
}
