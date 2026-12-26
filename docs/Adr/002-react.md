# Decisión de frontend (2026-12-25)

El cambio solicitado en el issue #2 sustituye Vue y Pinia por React 19. Se mantienen TypeScript, Vite y el contrato HTTP. La vista de estado es la única consumidora de los datos de salud, por lo que usa estado local con hooks. Si varias vistas necesitan compartir datos, se evaluará entonces un contexto o una biblioteca de estado global. Las pruebas de componentes usan React Testing Library y Vitest.
