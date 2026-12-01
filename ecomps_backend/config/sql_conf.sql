
CREATE TABLE User(
    Id int unsigned NOT NULL AUTO_INCREMENT PRIMARY KEY,
    UserName varchar(200) NOT NULL,
    Password varchar(200) NOT NULL,
    Email varchar(200) NOT NULL
);

-- All information about a user
CREATE TABLE UserInformation(
    Id int unsigned NOT NULL AUTO_INCREMENT PRIMARY KEY,
    IsVerified bool,
    HasTenant bool,

    IsDisabled bool,
    DisabledReason varchar(255),

    LastLogin DATETIME,
    LastPwChange DATETIME,
    CreatedAt DATETIME,
    UserId int unsigned NOT NULL,
);


CREATE TABLE Tenant(
    Id UUID NOT NULL PRIMARY KEY, -- This gets created by the application itself
    Name varchar(150) NOT NULL,
    CreatedAt DATETIME,
    IsDisabled bool,
    AdminUserId int unsigned NOT NULL,
);

CREATE TABLE TenantUser(
    Id int unsigned NOT NULL AUTO_INCREMENT PRIMARY KEY,
    UserId int unsigned NOT NULL,
    TenantId UUID NOT NULL
);



-- TODO: add more stuff and dont forgett:
-- - OAuth applications and scopes
-- - Authentication state tokens and generel tokens
-- - The other important stuff



-- ==============================================================================
--                          FOREIGN KEY edit on tables
-- ==============================================================================

ALTER TABLE UserInformation
    ADD CONSTRAINT FK_UserInformationUser_Id FOREIGN KEY (UserId) REFERENCES User(Id);

ALTER TABLE Tenant
    ADD CONSTRAINT FK_Tenant_User_Id FOREIGN KEY (AdminUserId) REFERENCES User(Id);

ALTER TABLE TenantUser
    ADD CONSTRAINT FK_UserTenantTenant_Id FOREIGN KEY (TenantId) REFERENCES Tenant(Id),
    ADD CONSTRAINT FK_UserTenantUser_Id FOREIGN KEY (UserId) REFERENCES User(Id);
